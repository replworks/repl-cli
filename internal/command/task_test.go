package command

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTaskPrintsCompleteTaskThenDefinitions(t *testing.T) {
	nextProject(t, "- [x] T-001 One\n  - Satisfies: FR-001; C3\n\n- [ ] T-002 Two\n")

	code, stdout, _ := runApp(t, "task", "T-001")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stdout = %q)", code, stdout)
	}
	order := []string{"- [x] T-001 One", "  - Satisfies: FR-001; C3", "- FR-001: one", "### C3. Third", "- C3 body"}
	last := -1
	for _, want := range order {
		i := strings.Index(stdout, want)
		if i <= last {
			t.Fatalf("stdout = %q, want %q in order", stdout, order)
		}
		last = i
	}
	if strings.Contains(stdout, "T-002") {
		t.Fatalf("stdout = %q, want only the given task", stdout)
	}
}

func TestTaskReportsMissingReferenceWithExitZero(t *testing.T) {
	nextProject(t, "- [ ] T-001 One\n  - AC-999\n")

	code, stdout, _ := runApp(t, "task", "T-001")

	if code != 0 || !strings.Contains(stdout, "AC-999: no definition") {
		t.Fatalf("exit code = %d, stdout = %q", code, stdout)
	}
}

func TestTaskUndefinedTaskExitsOne(t *testing.T) {
	nextProject(t, "- [ ] T-001 One\n")

	code, stdout, _ := runApp(t, "task", "T-999")

	if code != 1 || strings.TrimSpace(stdout) != "T-999: no definition" {
		t.Fatalf("exit code = %d, stdout = %q", code, stdout)
	}
}

func TestTaskUndefinedTaskJSON(t *testing.T) {
	nextProject(t, "- [ ] T-001 One\n")

	code, stdout, _ := runApp(t, "task", "T-999", "--json")

	if code != 1 || strings.TrimSpace(stdout) != `{"task":null,"definitions":[],"missing":["T-999"],"errors":[]}` {
		t.Fatalf("exit code = %d, stdout = %q", code, stdout)
	}
}

func TestTaskInvalidArgumentsReadNoFile(t *testing.T) {
	for _, args := range [][]string{{"task"}, {"task", "FR-001"}, {"task", "foo"}, {"task", "T-001", "T-002"}} {
		// A directory without documents: reading TASKS.md would add a second error line.
		t.Chdir(t.TempDir())

		code, stdout, _ := runApp(t, args...)

		if code != 2 || strings.Count(stdout, "repl: ") != 1 {
			t.Fatalf("args = %q: exit code = %d, stdout = %q", args, code, stdout)
		}
	}
}

func TestTaskWithoutTasksExitsTwo(t *testing.T) {
	t.Chdir(t.TempDir())

	code, stdout, _ := runApp(t, "task", "T-001")

	if code != 2 || strings.Count(stdout, "repl: ") != 1 {
		t.Fatalf("exit code = %d, stdout = %q", code, stdout)
	}
}

func TestTaskUnreadableArchitecture(t *testing.T) {
	dir := nextProject(t, "- [ ] T-001 One\n  - C3\n")
	path := filepath.Join(dir, ".replworks", "ARCHITECTURE.md")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}

	code, stdout, _ := runApp(t, "task", "T-001")

	if code != 2 || strings.Count(stdout, "repl: ") != 1 || strings.Contains(stdout, "C3: no definition") {
		t.Fatalf("exit code = %d, stdout = %q", code, stdout)
	}
}

func TestTaskWritesNothing(t *testing.T) {
	dir := nextProject(t, "- [ ] T-001 One\n  - FR-001 AC-999\n")
	before := snapshotTree(t, dir)

	runApp(t, "task", "T-001")

	if after := snapshotTree(t, dir); after != before {
		t.Fatalf("tree changed:\nbefore %s\nafter  %s", before, after)
	}
}

func TestTaskJSONMatchesTextExitCode(t *testing.T) {
	nextProject(t, "- [x] T-001 One\n  - FR-001, C3\n")

	code, stdout, _ := runApp(t, "task", "T-001", "--json")

	if code != 0 || strings.Count(stdout, "\n") != 1 || !strings.HasPrefix(stdout, `{"task":{"id":"T-001","path":".replworks/TASKS.md","line":1,`) || !strings.Contains(stdout, `"missing":[],"errors":[]}`) {
		t.Fatalf("exit code = %d, stdout = %q", code, stdout)
	}
}
