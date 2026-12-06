// Package rule evaluates the check rules over gathered facts and owns the rule
// identifiers, their fixed evaluation order, and their violation messages.
package rule

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/replworks/repl-cli/internal/agentblock"
	"github.com/replworks/repl-cli/internal/definition"
	"github.com/replworks/repl-cli/internal/docline"
	"github.com/replworks/repl-cli/internal/fact"
	"github.com/replworks/repl-cli/internal/ledger"
	"github.com/replworks/repl-cli/internal/mark"
)

// RuleDocumentsExist is reported for each authoritative document that does not
// exist.
const RuleDocumentsExist = "documents-exist"

// RuleTaskIDsUnchanged is reported for each task ID that exists on the base
// branch and does not exist in the working tree.
const RuleTaskIDsUnchanged = "task-ids-unchanged"

// RuleSingleTaskCompletion is reported when the working tree holds more than
// one newly complete task.
const RuleSingleTaskCompletion = "single-task-completion"

// RuleNoUnverified is reported for each UNVERIFIED mark while the working tree
// holds at least one newly complete task.
const RuleNoUnverified = "no-unverified"

// RuleAgentsCanonical is reported for an AGENTS.md that differs from the
// expected AGENTS.md or contains an unclosed block opening line.
const RuleAgentsCanonical = "agents-canonical"

// RuleDuplicateDefinition is reported for each identifier defined more than
// once in its defining document, including a task ID on two or more task
// entries of TASKS.md.
const RuleDuplicateDefinition = "duplicate-definition"

// RuleUnresolvedReference is reported for each identifier that appears in
// TASKS.md without a definition in its defining document.
const RuleUnresolvedReference = "unresolved-reference"

// RuleTasksRecognized is reported when TASKS.md exists and contains no task.
const RuleTasksRecognized = "tasks-recognized"

// RuleTaskEntryForm is reported for each TASKS.md line that looks like a task
// entry but is not one, and for each task whose task ID is not a T identifier.
const RuleTaskEntryForm = "task-entry-form"

// RuleDefinitionForm is reported for each malformed definition line in
// PRODUCT_SPEC.md and ARCHITECTURE.md.
const RuleDefinitionForm = "definition-form"

const (
	agentsPath       = "AGENTS.md"
	tasksPath        = ".replworks/TASKS.md"
	productSpecPath  = ".replworks/PRODUCT_SPEC.md"
	architecturePath = ".replworks/ARCHITECTURE.md"
)

// Violation is a failed rule.
type Violation struct {
	Rule    string
	Path    string
	Message string
}

// Document is the fact of one authoritative document.
type Document struct {
	Path string
	Text fact.Fact[string]
}

// MarkList is the fact of the marks of one document.
type MarkList struct {
	Path  string
	Marks fact.Fact[[]mark.Mark]
}

// Facts is the bundle of facts that rule evaluation reads.
type Facts struct {
	Documents     []Document
	Agents        fact.Fact[string]
	Canonical     fact.Fact[string]
	WorkingLedger fact.Fact[ledger.Ledger]
	BaseLedger    fact.Fact[ledger.Ledger]
	MarkLists     []MarkList
	ProductSpec   fact.Fact[string]
	Architecture  fact.Fact[string]
	TasksText     fact.Fact[string]
}

// Evaluator owns the rule identifiers, their evaluation order, and their
// violation messages.
type Evaluator struct{}

// Evaluate returns the violations of every rule whose preconditions hold, in
// the fixed rule order.
func (Evaluator) Evaluate(facts Facts) []Violation {
	var violations []Violation

	for _, evaluate := range order {
		violations = append(violations, evaluate(facts)...)
	}

	return violations
}

// order is the fixed rule evaluation order.
var order = []func(Facts) []Violation{
	documentsExist,
	taskIDsUnchanged,
	singleTaskCompletion,
	noUnverified,
	agentsCanonical,
	duplicateDefinition,
	unresolvedReference,
	tasksRecognized,
	taskEntryForm,
	definitionForm,
}

func documentsExist(facts Facts) []Violation {
	var violations []Violation

	for _, document := range facts.Documents {
		if !document.Text.IsAbsent() {
			continue
		}

		violations = append(violations, Violation{
			Rule:    RuleDocumentsExist,
			Path:    document.Path,
			Message: "document does not exist",
		})
	}

	return violations
}

func taskIDsUnchanged(facts Facts) []Violation {
	if !facts.WorkingLedger.IsPresent() || facts.BaseLedger.IsFailed() {
		return nil
	}

	base := ledger.Ledger{}
	if facts.BaseLedger.IsPresent() {
		base = facts.BaseLedger.Value()
	}

	var violations []Violation
	working := facts.WorkingLedger.Value().IDs

	for _, id := range base.IDs {
		if slices.Contains(working, id) {
			continue
		}

		violations = append(violations, Violation{
			Rule:    RuleTaskIDsUnchanged,
			Path:    tasksPath,
			Message: fmt.Sprintf("missing task ID %s", id),
		})
	}

	return violations
}

func singleTaskCompletion(facts Facts) []Violation {
	count, ok := newlyCompleteCount(facts)
	if !ok || count <= 1 {
		return nil
	}

	return []Violation{{
		Rule:    RuleSingleTaskCompletion,
		Path:    tasksPath,
		Message: fmt.Sprintf("%d tasks are newly complete", count),
	}}
}

// newlyCompleteCount counts the working entries that are complete and whose
// task ID is not complete in the base ledger. Entries are counted
// individually, so duplicate IDs are separate entries. The second result is
// false when the rule preconditions do not hold.
func newlyCompleteCount(facts Facts) (int, bool) {
	ids, ok := newlyComplete(facts)
	return len(ids), ok
}

func noUnverified(facts Facts) []Violation {
	tasks, ok := newlyComplete(facts)
	if !ok || len(tasks) == 0 {
		return nil
	}
	for _, list := range facts.MarkLists {
		if list.Marks.IsFailed() {
			return nil
		}
	}

	docs := map[string]string{}
	for _, text := range []struct {
		path string
		fact fact.Fact[string]
	}{
		{definition.ProductSpecPath, facts.ProductSpec},
		{definition.ArchitecturePath, facts.Architecture},
		{definition.TasksPath, facts.TasksText},
	} {
		if text.fact.IsPresent() {
			docs[text.path] = text.fact.Value()
		}
	}

	excerpts := make([]definition.Excerpt, 0, len(tasks))
	for _, id := range tasks {
		if task, found := definition.FindTask(id, docs[definition.TasksPath]); found {
			excerpts = append(excerpts, task)
		}
	}

	var violations []Violation
	for _, list := range facts.MarkLists {
		if !list.Marks.IsPresent() {
			continue
		}
		for _, m := range list.Marks.Value() {
			for _, task := range excerpts {
				if inScope(m, task, docs) {
					violations = append(violations, Violation{Rule: RuleNoUnverified, Path: list.Path,
						Message: fmt.Sprintf("UNVERIFIED mark on line %d is in scope of %s", m.Line, task.ID)})
					break
				}
			}
		}
	}
	return violations
}

// newlyComplete returns the IDs of the newly complete tasks in working ledger
// order, and false when the ledgers do not allow the comparison.
func newlyComplete(facts Facts) ([]string, bool) {
	if !facts.WorkingLedger.IsPresent() || facts.BaseLedger.IsFailed() {
		return nil, false
	}

	complete := map[string]bool{}
	if facts.BaseLedger.IsPresent() {
		for _, entry := range facts.BaseLedger.Value().Entries {
			if entry.Complete {
				complete[entry.ID] = true
			}
		}
	}

	var ids []string
	for _, entry := range facts.WorkingLedger.Value().Entries {
		if entry.Complete && !complete[entry.ID] {
			ids = append(ids, entry.ID)
		}
	}
	return ids, true
}

// inScope reports whether the mark m is in scope of the task with excerpt
// task: the task references an identifier whose first definition line lies in
// the marked section, or one excerpt line names both the mark's document file
// and the marked section title.
func inScope(m mark.Mark, task definition.Excerpt, docs map[string]string) bool {
	text := task.Text()
	for _, id := range definition.References(text, task.ID, docs) {
		if definition.DocumentOf(id) != m.Path {
			continue
		}
		if found, ok := definition.Find(id, docs[m.Path]); ok && found.Line >= m.Line && found.Line < m.End {
			return true
		}
	}

	if m.Title == "" {
		return false
	}
	file := path.Base(m.Path)
	for _, line := range docline.Classify(text) {
		if !line.InsideFence && strings.Contains(line.Text, file) && strings.Contains(line.Text, m.Title) {
			return true
		}
	}
	return false
}

func agentsCanonical(facts Facts) []Violation {
	if !facts.Agents.IsPresent() || !facts.Canonical.IsPresent() {
		return nil
	}
	expected, err := agentblock.Expected(facts.Agents.Value(), facts.Canonical.Value())
	if err != nil {
		return []Violation{{
			Rule:    RuleAgentsCanonical,
			Path:    agentsPath,
			Message: err.Error(),
		}}
	}
	if facts.Agents.Value() == expected {
		return nil
	}

	return []Violation{{
		Rule:    RuleAgentsCanonical,
		Path:    agentsPath,
		Message: "AGENTS.md differs from the canonical AGENTS.md",
	}}
}

var (
	productSpecDefinition  = regexp.MustCompile(`^(?:[ \t]*- ((?:FR|EL|ERR|AC)-[0-9]{3}): |[ \t]*- (UF-[0-9]{3})(?:: | )|### (SCR-[0-9]{3}[A-Z]?) )`)
	architectureDefinition = regexp.MustCompile(`^### (C[0-9]+)\. `)
	referencePattern       = regexp.MustCompile(`((?:FR|EL|ERR|AC|UF)-[0-9]{3}|SCR-[0-9]{3}[A-Z]?|C[0-9]+)`)
)

func duplicateDefinition(facts Facts) []Violation {
	var violations []Violation

	for _, spec := range []struct {
		path  string
		match func(docline.Line) (string, bool)
		text  fact.Fact[string]
	}{
		{productSpecPath, patternDefinition(productSpecDefinition), facts.ProductSpec},
		{architecturePath, patternDefinition(architectureDefinition), facts.Architecture},
		{tasksPath, taskDefinition, facts.TasksText},
	} {
		if !spec.text.IsPresent() {
			continue
		}

		definitions := map[string][]int{}
		for _, line := range docline.Classify(spec.text.Value()) {
			if line.InsideFence {
				continue
			}
			id, ok := spec.match(line)
			if !ok {
				continue
			}
			definitions[id] = append(definitions[id], line.Number)
		}

		ids := make([]string, 0, len(definitions))
		for id := range definitions {
			ids = append(ids, id)
		}
		slices.Sort(ids)

		for _, id := range ids {
			lines := definitions[id]
			if len(lines) < 2 {
				continue
			}

			violations = append(violations, Violation{
				Rule:    RuleDuplicateDefinition,
				Path:    spec.path,
				Message: fmt.Sprintf("identifier %s is defined on lines %s", id, joinInts(lines)),
			})
		}
	}

	return violations
}

// patternDefinition returns a matcher of the definition lines whose
// identifier is the first non-empty group of pattern.
func patternDefinition(pattern *regexp.Regexp) func(docline.Line) (string, bool) {
	return func(line docline.Line) (string, bool) {
		return matchDefinition(pattern, line.Text)
	}
}

// taskDefinition matches a task entry whose task ID is a T identifier.
func taskDefinition(line docline.Line) (string, bool) {
	id, _, ok := ledger.ParseEntry(line)
	if !ok || !taskIDForm.MatchString(id) {
		return "", false
	}

	return id, true
}

func matchDefinition(pattern *regexp.Regexp, line string) (string, bool) {
	match := pattern.FindStringSubmatch(line)
	if match == nil {
		return "", false
	}
	for _, group := range match[1:] {
		if group != "" {
			return group, true
		}
	}

	return "", false
}

func joinInts(numbers []int) string {
	parts := make([]string, len(numbers))
	for i, number := range numbers {
		parts[i] = fmt.Sprintf("%d", number)
	}

	return strings.Join(parts, ", ")
}

func isWordChar(char byte) bool {
	switch {
	case char >= 'A' && char <= 'Z':
		return true
	case char >= 'a' && char <= 'z':
		return true
	case char >= '0' && char <= '9':
		return true
	default:
		return char == '_'
	}
}

func unresolvedReference(facts Facts) []Violation {
	if !facts.TasksText.IsPresent() {
		return nil
	}

	defined := map[string]bool{}
	if facts.ProductSpec.IsPresent() {
		for _, line := range docline.Classify(facts.ProductSpec.Value()) {
			if line.InsideFence {
				continue
			}
			if id, ok := matchDefinition(productSpecDefinition, line.Text); ok {
				defined[id] = true
			}
		}
	}

	architectureDefined := map[string]bool{}
	if facts.Architecture.IsPresent() {
		for _, line := range docline.Classify(facts.Architecture.Value()) {
			if line.InsideFence {
				continue
			}
			if id, ok := matchDefinition(architectureDefinition, line.Text); ok {
				architectureDefined[id] = true
			}
		}
	}

	firstLine := map[string]int{}
	var order []string
	for _, line := range docline.Classify(facts.TasksText.Value()) {
		if line.InsideFence {
			continue
		}
		text := line.Text
		for _, position := range referencePattern.FindAllStringIndex(text, -1) {
			start, end := position[0], position[1]
			if start > 0 && isWordChar(text[start-1]) {
				continue
			}
			if end < len(text) && isWordChar(text[end]) {
				continue
			}

			id := text[start:end]
			if _, seen := firstLine[id]; seen {
				continue
			}
			firstLine[id] = line.Number
			order = append(order, id)
		}
	}

	var violations []Violation
	for _, id := range order {
		switch {
		case strings.HasPrefix(id, "C"):
			if !facts.Architecture.IsPresent() || architectureDefined[id] {
				continue
			}
		default:
			if !facts.ProductSpec.IsPresent() || defined[id] {
				continue
			}
		}

		violations = append(violations, Violation{
			Rule:    RuleUnresolvedReference,
			Path:    tasksPath,
			Message: fmt.Sprintf("identifier %s is referenced but never defined (first appearance on line %d)", id, firstLine[id]),
		})
	}

	return violations
}

func tasksRecognized(facts Facts) []Violation {
	if !facts.WorkingLedger.IsPresent() || facts.WorkingLedger.Value().Total > 0 {
		return nil
	}

	return []Violation{{
		Rule:    RuleTasksRecognized,
		Path:    tasksPath,
		Message: "no task entry is recognized",
	}}
}

var (
	nearEntry       = regexp.MustCompile(`^[-*+] *\[`)
	taskIDForm      = regexp.MustCompile(`^T-[0-9]+$`)
	productSpecIDs  = `((?:FR|EL|ERR|AC|UF)-[0-9]{3}|SCR-[0-9]{3}[A-Z]?)`
	architectureIDs = `(C[0-9]+|AR-[0-9]+)`
)

func taskEntryForm(facts Facts) []Violation {
	if !facts.TasksText.IsPresent() {
		return nil
	}

	var violations []Violation
	for _, line := range docline.Classify(facts.TasksText.Value()) {
		if line.InsideFence {
			continue
		}

		id, _, ok := ledger.ParseEntry(line)
		var message string
		switch {
		case ok && !taskIDForm.MatchString(id):
			message = fmt.Sprintf("task ID %s on line %d is not of the form T-<number>", id, line.Number)
		case !ok && nearEntry.MatchString(line.Text):
			message = fmt.Sprintf("line %d looks like a task but is not a task entry (expected \"- [ ] T-<number> <title>\")", line.Number)
		default:
			continue
		}

		violations = append(violations, Violation{Rule: RuleTaskEntryForm, Path: tasksPath, Message: message})
	}

	return violations
}

// malformedPatterns returns the heading and item patterns of malformed
// definition lines for the identifier forms ids.
func malformedPatterns(ids string) (*regexp.Regexp, *regexp.Regexp) {
	heading := regexp.MustCompile("^#{1,6} +(?:\\*\\*|`)?" + ids)
	item := regexp.MustCompile("^[ \\t]*(?:[-*+] +)?(?:\\*\\*|`)?" + ids + "(?:\\*\\*|`)?[:.]")

	return heading, item
}

var (
	productSpecHeading, productSpecItem   = malformedPatterns(productSpecIDs)
	architectureHeading, architectureItem = malformedPatterns(architectureIDs)
)

func definitionForm(facts Facts) []Violation {
	var violations []Violation

	for _, spec := range []struct {
		path          string
		heading, item *regexp.Regexp
		text          fact.Fact[string]
	}{
		{productSpecPath, productSpecHeading, productSpecItem, facts.ProductSpec},
		{architecturePath, architectureHeading, architectureItem, facts.Architecture},
	} {
		if !spec.text.IsPresent() {
			continue
		}

		for _, line := range docline.Classify(spec.text.Value()) {
			if line.InsideFence {
				continue
			}
			id, ok := malformedID(spec.heading, spec.item, line.Text)
			if !ok || definition.IsDefinitionLine(id, line) {
				continue
			}

			violations = append(violations, Violation{
				Rule:    RuleDefinitionForm,
				Path:    spec.path,
				Message: fmt.Sprintf("identifier %s on line %d is not written as a definition line", id, line.Number),
			})
		}
	}

	return violations
}

// malformedID returns the identifier of a line that matches the heading or
// item form of a malformed definition line.
func malformedID(heading, item *regexp.Regexp, text string) (string, bool) {
	if match := heading.FindStringSubmatchIndex(text); match != nil {
		end := match[3]
		if end == len(text) || text[end] == '_' || (!isWordChar(text[end]) && text[end] != '-') {
			return text[match[2]:end], true
		}
	}
	if match := item.FindStringSubmatch(text); match != nil {
		return match[1], true
	}

	return "", false
}
