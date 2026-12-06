package command

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/replworks/repl-cli/internal/checkproject"
	"github.com/replworks/repl-cli/internal/rule"
)

func TestCheckReportsMissingDocuments(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(recordedText(t)), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	initRepository(t, dir)
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))
	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{
		"documents-exist .replworks/PRODUCT_SPEC.md: document does not exist",
		"documents-exist .replworks/TECH_STACK.md: document does not exist",
		"documents-exist .replworks/ARCHITECTURE.md: document does not exist",
		"documents-exist .replworks/TASKS.md: document does not exist",
	}
	if len(lines) != len(want) {
		t.Fatalf("output = %q, want %d lines", stdout, len(want))
	}
	for i, line := range want {
		if lines[i] != line {
			t.Fatalf("line %d = %q, want %q", i+1, lines[i], line)
		}
	}

	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestCheckExitsZeroWithoutViolation(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	initRepository(t, dir)

	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))
	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stdout = %q)", code, stdout)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestCheckReportsAnExecutionErrorTogetherWithViolations(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	if err := os.RemoveAll(filepath.Join(dir, ".replworks", "TECH_STACK.md")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, ".replworks", "ARCHITECTURE.md")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".replworks", "ARCHITECTURE.md"), 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	initRepository(t, dir)

	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))
	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.Contains(stdout, "documents-exist .replworks/TECH_STACK.md: document does not exist") {
		t.Fatalf("stdout = %q, want the missing document as a violation", stdout)
	}
	if strings.Contains(stdout, "documents-exist .replworks/ARCHITECTURE.md") {
		t.Fatalf("stdout = %q, want no violation for the unreadable document", stdout)
	}
	if got := strings.Count(stdout, "repl: "); got != 1 {
		t.Fatalf("stdout = %q, want one error line, got %d", stdout, got)
	}
	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestCheckRejectsArguments(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	code, stdout, stderr := runCommand(t, nil, "check", "extra")

	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "unknown command") {
		t.Fatalf("stderr = %q, want it to reject the extra argument", stderr)
	}
}

func TestRenderCheck(t *testing.T) {
	tests := []struct {
		name       string
		outcome    checkproject.Outcome
		wantCode   int
		wantStdout string
	}{
		{
			name:       "no violation",
			outcome:    checkproject.Outcome{},
			wantCode:   0,
			wantStdout: "",
		},
		{
			name: "violations",
			outcome: checkproject.Outcome{Violations: []rule.Violation{
				{Rule: rule.RuleDocumentsExist, Path: ".replworks/TASKS.md", Message: "document does not exist"},
				{Rule: rule.RuleDocumentsExist, Path: ".replworks/PRODUCT_SPEC.md", Message: "document does not exist"},
			}},
			wantCode:   1,
			wantStdout: "documents-exist .replworks/TASKS.md: document does not exist\ndocuments-exist .replworks/PRODUCT_SPEC.md: document does not exist\n",
		},
		{
			name: "violations and errors",
			outcome: checkproject.Outcome{
				Violations: []rule.Violation{
					{Rule: rule.RuleDocumentsExist, Path: ".replworks/TASKS.md", Message: "document does not exist"},
				},
				Errors: []error{errors.New("reading .replworks/ARCHITECTURE.md: permission denied")},
			},
			wantCode:   2,
			wantStdout: "documents-exist .replworks/TASKS.md: document does not exist\nrepl: reading .replworks/ARCHITECTURE.md: permission denied\n",
		},
		{
			name:       "errors without violations",
			outcome:    checkproject.Outcome{Errors: []error{errors.New("reading AGENTS.md: permission denied")}},
			wantCode:   2,
			wantStdout: "repl: reading AGENTS.md: permission denied\n",
		},
		{
			name: "every rule in order before every error",
			outcome: checkproject.Outcome{
				Violations: []rule.Violation{
					{Rule: rule.RuleDocumentsExist, Path: ".replworks/TECH_STACK.md", Message: "document does not exist"},
					{Rule: rule.RuleTaskIDsUnchanged, Path: ".replworks/TASKS.md", Message: "missing task ID T-003"},
					{Rule: rule.RuleTaskIDsUnchanged, Path: ".replworks/TASKS.md", Message: "missing task ID T-004"},
					{Rule: rule.RuleSingleTaskCompletion, Path: ".replworks/TASKS.md", Message: "2 tasks are newly complete"},
					{Rule: rule.RuleNoUnverified, Path: ".replworks/PRODUCT_SPEC.md", Message: "UNVERIFIED mark on line 1"},
					{Rule: rule.RuleNoUnverified, Path: ".replworks/ARCHITECTURE.md", Message: "UNVERIFIED mark on line 2"},
					{Rule: rule.RuleAgentsCanonical, Path: "AGENTS.md", Message: "AGENTS.md differs from the canonical AGENTS.md"},
				},
				Errors: []error{
					errors.New("reading .replworks/TASKS.md: permission denied"),
					errors.New("the base branch release does not exist in the repository"),
				},
			},
			wantCode: 2,
			wantStdout: "" +
				"documents-exist .replworks/TECH_STACK.md: document does not exist\n" +
				"task-ids-unchanged .replworks/TASKS.md: missing task ID T-003\n" +
				"task-ids-unchanged .replworks/TASKS.md: missing task ID T-004\n" +
				"single-task-completion .replworks/TASKS.md: 2 tasks are newly complete\n" +
				"no-unverified .replworks/PRODUCT_SPEC.md: UNVERIFIED mark on line 1\n" +
				"no-unverified .replworks/ARCHITECTURE.md: UNVERIFIED mark on line 2\n" +
				"agents-canonical AGENTS.md: AGENTS.md differs from the canonical AGENTS.md\n" +
				"repl: reading .replworks/TASKS.md: permission denied\n" +
				"repl: the base branch release does not exist in the repository\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buffer bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetOut(&buffer)

			code := renderCheck(cmd, tt.outcome)

			if code != tt.wantCode {
				t.Fatalf("exit code = %d, want %d", code, tt.wantCode)
			}
			if buffer.String() != tt.wantStdout {
				t.Fatalf("stdout = %q, want %q", buffer.String(), tt.wantStdout)
			}
		})
	}
}

func writeDocuments(t *testing.T, dir, agents string) {
	t.Helper()

	texts := map[string]string{
		filepath.Join("AGENTS.md"):                     agents,
		filepath.Join(".replworks", "PRODUCT_SPEC.md"): "# PRODUCT_SPEC.md\n",
		filepath.Join(".replworks", "TECH_STACK.md"):   "# TECH_STACK.md\n",
		filepath.Join(".replworks", "ARCHITECTURE.md"): "# ARCHITECTURE.md\n",
		filepath.Join(".replworks", "TASKS.md"):        "# TASKS.md\n\n- [ ] T-001 Build\n",
	}

	if err := os.Mkdir(filepath.Join(dir, ".replworks"), 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	for path, text := range texts {
		if err := os.WriteFile(filepath.Join(dir, path), []byte(text), 0o644); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}
}

func TestCheckReportsADifferentAgentsMD(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, "# stale\n")
	initRepository(t, dir)
	t.Chdir(dir)

	client, transport := servePage(t, string(recordedPage(t)))

	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{"agents-canonical AGENTS.md: AGENTS.md differs from the canonical AGENTS.md"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}

	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
	if got := transport.requested(); len(got) != 1 {
		t.Fatalf("requests = %q, want 1", got)
	}
}

func TestCheckReportsALineEndingDifference(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, strings.ReplaceAll(recordedText(t), "\n", "\r\n"))
	initRepository(t, dir)
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.Contains(stdout, "agents-canonical AGENTS.md") {
		t.Fatalf("stdout = %q, want an agents-canonical violation", stdout)
	}
}

func TestCheckDoesNotReportAnIdenticalAgentsMD(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	initRepository(t, dir)
	t.Chdir(dir)

	client, transport := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stdout = %q)", code, stdout)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if got := transport.requested(); len(got) != 1 {
		t.Fatalf("requests = %q, want the canonical text retrieved exactly once", got)
	}
}

func TestCheckReportsAnAbsentAgentsMDOnlyOnce(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, "# stale\n")
	if err := os.Remove(filepath.Join(dir, "AGENTS.md")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	initRepository(t, dir)
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if strings.Contains(stdout, "agents-canonical") {
		t.Fatalf("stdout = %q, want no agents-canonical violation", stdout)
	}

	lines := errorLines(t, stdout)
	want := []string{"documents-exist AGENTS.md: document does not exist"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestCheckReportsAnUnobtainableCanonicalText(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, "# stale\n")
	if err := os.Remove(filepath.Join(dir, ".replworks", "TASKS.md")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	initRepository(t, dir)
	t.Chdir(dir)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	client := &http.Client{Transport: &recordingTransport{target: server.URL}}

	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	if len(lines) != 2 {
		t.Fatalf("stdout = %q, want the violation and the error", stdout)
	}
	if lines[0] != "documents-exist .replworks/TASKS.md: document does not exist" {
		t.Fatalf("line 1 = %q, want the documents-exist violation first", lines[0])
	}
	if !strings.HasPrefix(lines[1], "repl: ") {
		t.Fatalf("line 2 = %q, want the execution error second", lines[1])
	}
	if strings.Contains(stdout, "agents-canonical") {
		t.Fatalf("stdout = %q, want no agents-canonical violation", stdout)
	}

	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestCheckUsesTheGivenBaseBranch(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	initRepository(t, dir)
	gitCommand(t, dir, "checkout", "-q", "-b", "dev")
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))
	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check", "--base", "dev")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stdout = %q)", code, stdout)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestCheckReportsAMissingBaseBranch(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	initRepository(t, dir)
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check", "--base", "nope")

	if code != 2 {
		t.Fatalf("exit code = %d, want 2 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{"repl: the base branch nope does not exist in the repository"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestCheckUsesMainWithoutTheBaseOption(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	gitCommand(t, dir, "init", "-q", "-b", "trunk")
	gitCommand(t, dir, "add", "-A")
	gitCommand(t, dir, "-c", "commit.gpgsign=false", "commit", "-q", "-m", "project")
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 2 {
		t.Fatalf("exit code = %d, want 2 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{"repl: the base branch main does not exist in the repository"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestCheckAcceptsASubdirectoryOfARepository(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	writeDocuments(t, sub, recordedText(t))
	initRepository(t, dir)
	t.Chdir(sub)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stdout = %q)", code, stdout)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestCheckRejectsAnOptionLikeBaseBranch(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	initRepository(t, dir)
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check", "--base=-upload-pack=/bin/false")

	if code != 2 {
		t.Fatalf("exit code = %d, want 2 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.Contains(stdout, "repl: the base branch") {
		t.Fatalf("stdout = %q, want the base branch error", stdout)
	}
}

func initRepository(t *testing.T, dir string) {
	t.Helper()

	gitCommand(t, dir, "init", "-q", "-b", "main")
	gitCommand(t, dir, "add", "-A")
	gitCommand(t, dir, "-c", "commit.gpgsign=false", "commit", "-q", "-m", "project")
}

func gitCommand(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=repl-cli test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=repl-cli test",
		"GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL="+os.DevNull,
	)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, stderr.String())
	}
}

func TestCheckReportsRemovedTaskIDs(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [ ] T-001 first\n- [ ] T-002 second\n- [ ] T-003 third\n")
	initRepository(t, dir)
	writeTasks(t, dir, "- [ ] T-001 first\n")
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))
	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{
		"task-ids-unchanged .replworks/TASKS.md: missing task ID T-002",
		"task-ids-unchanged .replworks/TASKS.md: missing task ID T-003",
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestCheckDoesNotReportTaskIDsPresentInBoth(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [ ] T-001 first\n- [x] T-002 second\n")
	initRepository(t, dir)
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stdout = %q)", code, stdout)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestCheckDoesNotReportTaskIDsWithoutTasksOnTheBase(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	initRepository(t, dir)
	writeTasks(t, dir, "- [ ] T-001 first\n")
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stdout = %q)", code, stdout)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestCheckDoesNotReportTaskIDsWithoutTasksInTheWorkingTree(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [ ] T-001 first\n- [ ] T-002 second\n")
	initRepository(t, dir)
	if err := os.Remove(filepath.Join(dir, ".replworks", "TASKS.md")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{"documents-exist .replworks/TASKS.md: document does not exist"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func writeTasks(t *testing.T, dir, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Join(dir, ".replworks"), 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".replworks", "TASKS.md"), []byte(content), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
}

func TestCheckReportsMoreThanOneNewlyCompleteTask(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [ ] T-001 first\n- [ ] T-002 second\n")
	initRepository(t, dir)
	writeTasks(t, dir, "- [x] T-001 first\n- [x] T-002 second\n")
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{"single-task-completion .replworks/TASKS.md: 2 tasks are newly complete"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestCheckDoesNotReportOneNewlyCompleteTask(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [ ] T-001 first\n- [ ] T-002 second\n")
	initRepository(t, dir)
	writeTasks(t, dir, "- [x] T-001 first\n- [ ] T-002 second\n")
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stdout = %q)", code, stdout)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestCheckCountsEveryCompleteTaskWithoutTasksOnTheBase(t *testing.T) {
	tests := []struct {
		name    string
		tasks   string
		wantOne bool
	}{
		{name: "two complete", tasks: "- [x] T-001 first\n- [x] T-002 second\n", wantOne: true},
		{name: "one complete", tasks: "- [x] T-001 first\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeDocuments(t, dir, recordedText(t))
			initRepository(t, dir)
			writeTasks(t, dir, tt.tasks)
			t.Chdir(dir)

			client, _ := servePage(t, string(recordedPage(t)))
			before := directoryState(t, dir)

			code, stdout, stderr := runCommand(t, client, "check")

			want := 0
			if tt.wantOne {
				want = 1
			}
			if code != want {
				t.Fatalf("exit code = %d, want %d (stdout = %q)", code, want, stdout)
			}
			if lines := errorLines(t, stdout); (len(lines) == 1) != tt.wantOne {
				t.Fatalf("stdout = %q, want one violation: %v", stdout, tt.wantOne)
			}
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
			if after := directoryState(t, dir); after != before {
				t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
			}
		})
	}
}

func TestCheckCountsDuplicateTaskIDsAsSeparateEntries(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [ ] T-001 first\n")
	initRepository(t, dir)
	writeTasks(t, dir, "- [x] T-001 first\n- [x] T-001 first again\n")
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{
		"single-task-completion .replworks/TASKS.md: 2 tasks are newly complete",
		"duplicate-definition .replworks/TASKS.md: identifier T-001 is defined on lines 1, 2",
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestCheckReportsAnUnverifiedMark(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [ ] T-001 first\n")
	initRepository(t, dir)
	writeTasks(t, dir, "- [x] T-001 first\n  - PRODUCT_SPEC.md 1. Purpose\n")
	writeDocument(t, dir, filepath.Join(".replworks", "PRODUCT_SPEC.md"), "# PRODUCT_SPEC.md\n\n## 1. Purpose [UNVERIFIED]\n")
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))
	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{"no-unverified .replworks/PRODUCT_SPEC.md: UNVERIFIED mark on line 3 is in scope of T-001"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestCheckDoesNotReportAnUnverifiedMarkWithoutANewlyCompleteTask(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [x] T-001 first\n")
	initRepository(t, dir)
	writeDocument(t, dir, filepath.Join(".replworks", "PRODUCT_SPEC.md"), "## 1. Purpose [UNVERIFIED]\n")
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stdout = %q)", code, stdout)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestCheckReportsEveryUnverifiedMarkInOrder(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [ ] T-001 first\n")
	initRepository(t, dir)
	writeTasks(t, dir, "- [x] T-001 first\n")
	writeDocument(t, dir, filepath.Join(".replworks", "PRODUCT_SPEC.md"),
		"# PRODUCT_SPEC.md\n## 1. Purpose [UNVERIFIED]\n\n## 2. Scope [UNVERIFIED] and [UNVERIFIED]\n")
	writeDocument(t, dir, filepath.Join(".replworks", "TECH_STACK.md"), "## 6. CI [UNVERIFIED]\n")
	writeDocument(t, dir, filepath.Join(".replworks", "ARCHITECTURE.md"),
		"```\n## In a fence [UNVERIFIED]\n```\n## 7. Data Flow [UNVERIFIED]\n")
	if err := os.WriteFile(filepath.Join(dir, ".replworks", "TASKS.md"), []byte("- [x] T-001 first\n  - PRODUCT_SPEC.md 1. Purpose; PRODUCT_SPEC.md 2. Scope and; TECH_STACK.md 6. CI; ARCHITECTURE.md 7. Data Flow\n\nAdd [UNVERIFIED] here.\n"), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{
		"no-unverified .replworks/PRODUCT_SPEC.md: UNVERIFIED mark on line 2 is in scope of T-001",
		"no-unverified .replworks/PRODUCT_SPEC.md: UNVERIFIED mark on line 4 is in scope of T-001",
		"no-unverified .replworks/PRODUCT_SPEC.md: UNVERIFIED mark on line 4 is in scope of T-001",
		"no-unverified .replworks/TECH_STACK.md: UNVERIFIED mark on line 1 is in scope of T-001",
		"no-unverified .replworks/ARCHITECTURE.md: UNVERIFIED mark on line 4 is in scope of T-001",
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestCheckDoesNotReportMarksOfAnAbsentDocument(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [ ] T-001 first\n")
	initRepository(t, dir)
	writeTasks(t, dir, "- [x] T-001 first\n  - PRODUCT_SPEC.md 1. Purpose\n")
	writeDocument(t, dir, filepath.Join(".replworks", "PRODUCT_SPEC.md"), "## 1. Purpose [UNVERIFIED]\n")
	if err := os.Remove(filepath.Join(dir, ".replworks", "TECH_STACK.md")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{
		"documents-exist .replworks/TECH_STACK.md: document does not exist",
		"no-unverified .replworks/PRODUCT_SPEC.md: UNVERIFIED mark on line 1 is in scope of T-001",
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestCheckDoesNotReportMarksWithoutTasksInTheWorkingTree(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [x] T-001 first\n")
	initRepository(t, dir)
	writeDocument(t, dir, filepath.Join(".replworks", "PRODUCT_SPEC.md"), "## 1. Purpose [UNVERIFIED]\n")
	if err := os.Remove(filepath.Join(dir, ".replworks", "TASKS.md")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{"documents-exist .replworks/TASKS.md: document does not exist"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func writeDocument(t *testing.T, dir, rel, content string) {
	t.Helper()

	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
}

func TestCheckReportsEachUnreadableInputOnce(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [ ] T-001 first\n")
	initRepository(t, dir)
	if err := os.Remove(filepath.Join(dir, "AGENTS.md")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "AGENTS.md"), 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, ".replworks", "TASKS.md")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".replworks", "TASKS.md"), 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))
	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check", "--base", "release")

	if code != 2 {
		t.Fatalf("exit code = %d, want 2 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	if len(lines) != 3 {
		t.Fatalf("stdout = %q, want three error lines", stdout)
	}
	wants := []string{
		"repl: reading AGENTS.md: ",
		"repl: reading .replworks/TASKS.md: ",
		"repl: the base branch release does not exist in the repository",
	}
	for i, prefix := range wants {
		if !strings.HasPrefix(lines[i], prefix) {
			t.Fatalf("line %d = %q, want the prefix %q", i+1, lines[i], prefix)
		}
	}
	if strings.Contains(stdout, "documents-exist") {
		t.Fatalf("stdout = %q, want no violation line for an unreadable document", stdout)
	}
	if strings.Contains(stdout, "agents-canonical") {
		t.Fatalf("stdout = %q, want no agents-canonical line for an unreadable AGENTS.md", stdout)
	}
	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestCheckKeepsEvaluatedRulesWhenADocumentIsUnreadable(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [ ] T-001 first\n")
	initRepository(t, dir)
	writeTasks(t, dir, "- [x] T-001 first\n  - PRODUCT_SPEC.md 1. Purpose\n")
	writeDocument(t, dir, filepath.Join(".replworks", "PRODUCT_SPEC.md"), "## 1. Purpose [UNVERIFIED]\n")
	agents := filepath.Join(dir, "AGENTS.md")
	if err := os.Remove(agents); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.Mkdir(agents, 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 2 {
		t.Fatalf("exit code = %d, want 2 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	if len(lines) != 2 {
		t.Fatalf("stdout = %q, want one violation line and one error line", stdout)
	}
	if lines[0] != "no-unverified .replworks/PRODUCT_SPEC.md: UNVERIFIED mark on line 1 is in scope of T-001" {
		t.Fatalf("line 1 = %q, want the violation of a readable document", lines[0])
	}
	if !strings.HasPrefix(lines[1], "repl: reading AGENTS.md: ") {
		t.Fatalf("line 2 = %q, want the AGENTS.md error", lines[1])
	}
	if strings.Contains(stdout, "agents-canonical") {
		t.Fatalf("stdout = %q, want no agents-canonical line for an unreadable AGENTS.md", stdout)
	}
}

func TestCheckPrintsViolationsInRuleOrderBeforeErrors(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, "# stale\n")
	writeTasks(t, dir, "- [ ] T-001 first\n- [ ] T-002 second\n- [ ] T-003 third\n")
	initRepository(t, dir)
	writeTasks(t, dir, "- [x] T-001 first\n  - PRODUCT_SPEC.md 1. Purpose\n- [x] T-002 second\n")
	writeDocument(t, dir, filepath.Join(".replworks", "PRODUCT_SPEC.md"), "# PRODUCT_SPEC.md\n## 1. Purpose [UNVERIFIED]\n")
	if err := os.Remove(filepath.Join(dir, ".replworks", "TECH_STACK.md")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	agents := filepath.Join(dir, "AGENTS.md")
	if err := os.Remove(agents); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.Mkdir(agents, 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))
	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 2 {
		t.Fatalf("exit code = %d, want 2 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	lines := errorLines(t, stdout)
	want := []string{
		"documents-exist .replworks/TECH_STACK.md: document does not exist",
		"task-ids-unchanged .replworks/TASKS.md: missing task ID T-003",
		"single-task-completion .replworks/TASKS.md: 2 tasks are newly complete",
		"no-unverified .replworks/PRODUCT_SPEC.md: UNVERIFIED mark on line 2 is in scope of T-001",
	}
	if len(lines) != len(want)+1 {
		t.Fatalf("stdout = %q, want the violations followed by one error line", stdout)
	}
	for i, line := range want {
		if lines[i] != line {
			t.Fatalf("line %d = %q, want %q", i+1, lines[i], line)
		}
	}
	if last := lines[len(lines)-1]; !strings.HasPrefix(last, "repl: reading AGENTS.md: ") {
		t.Fatalf("last line = %q, want the AGENTS.md error", last)
	}
	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestCheckReportsADuplicateDefinition(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeDocument(t, dir, filepath.Join(".replworks", "PRODUCT_SPEC.md"), "# PRODUCT_SPEC.md\n- FR-001: first\n- FR-001: second\n")
	initRepository(t, dir)
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))
	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q, stderr = %q)", code, stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	lines := errorLines(t, stdout)
	want := []string{
		"duplicate-definition .replworks/PRODUCT_SPEC.md: identifier FR-001 is defined on lines 2, 3",
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestCheckReportsADuplicateTaskID(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeDocument(t, dir, filepath.Join(".replworks", "TASKS.md"), "# TASKS.md\n- [ ] T-001 First\n- [ ] T-002 Second\n- [ ] T-001 Again\n")
	initRepository(t, dir)
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))
	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q, stderr = %q)", code, stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	lines := errorLines(t, stdout)
	want := []string{
		"duplicate-definition .replworks/TASKS.md: identifier T-001 is defined on lines 2, 4",
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestCheckReportsAnUnresolvedReference(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeDocument(t, dir, filepath.Join(".replworks", "PRODUCT_SPEC.md"), "# PRODUCT_SPEC.md\n- AC-001: given\n")
	writeDocument(t, dir, filepath.Join(".replworks", "TASKS.md"), "# TASKS.md\n- [ ] T-001 references AC-999 and FR-999 and C99\n")
	initRepository(t, dir)
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))
	before := directoryState(t, dir)

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q, stderr = %q)", code, stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	lines := errorLines(t, stdout)
	want := []string{
		"unresolved-reference .replworks/TASKS.md: identifier AC-999 is referenced but never defined (first appearance on line 2)",
		"unresolved-reference .replworks/TASKS.md: identifier FR-999 is referenced but never defined (first appearance on line 2)",
		"unresolved-reference .replworks/TASKS.md: identifier C99 is referenced but never defined (first appearance on line 2)",
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if after := directoryState(t, dir); after != before {
		t.Fatalf("project directory changed:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestCheckExitsZeroWhenReferencesResolve(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeDocument(t, dir, filepath.Join(".replworks", "PRODUCT_SPEC.md"), "# PRODUCT_SPEC.md\n- AC-001: given\n- FR-001: given\n")
	writeDocument(t, dir, filepath.Join(".replworks", "ARCHITECTURE.md"), "# ARCHITECTURE.md\n### C1. Command Interface\n")
	writeDocument(t, dir, filepath.Join(".replworks", "TASKS.md"), "# TASKS.md\n- [ ] T-001 references AC-001 and FR-001 and C1\n")
	initRepository(t, dir)
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stdout = %q, stderr = %q)", code, stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if strings.Contains(stdout, "unresolved-reference") || strings.Contains(stdout, "duplicate-definition") {
		t.Fatalf("stdout = %q, want no cross-reference violations", stdout)
	}
}

func TestCheckDoesNotReportUnresolvedReferenceWithoutTasksInTheWorkingTree(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	initRepository(t, dir)
	if err := os.Remove(filepath.Join(dir, ".replworks", "TASKS.md")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.Contains(stdout, "documents-exist .replworks/TASKS.md") {
		t.Fatalf("stdout = %q, want a documents-exist line for TASKS.md", stdout)
	}
	if strings.Contains(stdout, "unresolved-reference") {
		t.Fatalf("stdout = %q, want no unresolved-reference line", stdout)
	}
}

func TestCheckDoesNotReportCrossReferenceRulesWhenADocumentIsUnreadable(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeDocument(t, dir, filepath.Join(".replworks", "TASKS.md"), "# TASKS.md\n- [ ] T-001 references AC-999\n")
	initRepository(t, dir)
	spec := filepath.Join(dir, ".replworks", "PRODUCT_SPEC.md")
	if err := os.Remove(spec); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.Mkdir(spec, 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "check")

	if code != 2 {
		t.Fatalf("exit code = %d, want 2 (stdout = %q)", code, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.Contains(stdout, "repl: reading .replworks/PRODUCT_SPEC.md") {
		t.Fatalf("stdout = %q, want an error line for the unreadable document", stdout)
	}
	if strings.Contains(stdout, "unresolved-reference") || strings.Contains(stdout, "duplicate-definition") {
		t.Fatalf("stdout = %q, want no cross-reference violation lines", stdout)
	}
}

func TestCheckJSONExitsOneWithViolations(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	writeTasks(t, dir, "- [ ] T-001 first\n- [x] T-002 second\n- [ ] T-003 third\n")
	initRepository(t, dir)
	writeTasks(t, dir, "- [x] T-001 first\n- [x] T-002 second\n- [x] T-003 third\n")
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "--json", "check")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stdout = %q, stderr = %q)", code, stdout, stderr)
	}

	value := parseJSON(t, stdout)
	violations, ok := value["violations"].([]any)
	if !ok || len(violations) != 1 {
		t.Fatalf("violations = %v, want one violation", value["violations"])
	}
	violation, ok := violations[0].(map[string]any)
	if !ok {
		t.Fatalf("violation = %v, want an object", violations[0])
	}
	if violation["rule"] != "single-task-completion" {
		t.Fatalf("rule = %v, want single-task-completion", violation["rule"])
	}
	if errors, ok := value["errors"].([]any); !ok || len(errors) != 0 {
		t.Fatalf("errors = %v, want empty array", value["errors"])
	}
}

func TestCheckJSONExitsZeroWithoutViolations(t *testing.T) {
	dir := t.TempDir()
	writeDocuments(t, dir, recordedText(t))
	initRepository(t, dir)
	t.Chdir(dir)

	client, _ := servePage(t, string(recordedPage(t)))

	code, stdout, stderr := runCommand(t, client, "--json", "check")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stdout = %q, stderr = %q)", code, stdout, stderr)
	}

	value := parseJSON(t, stdout)
	for _, key := range []string{"violations", "errors"} {
		items, ok := value[key].([]any)
		if !ok || len(items) != 0 {
			t.Fatalf("%s = %v, want empty array", key, value[key])
		}
	}
}
