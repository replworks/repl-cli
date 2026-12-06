package rule

import (
	"errors"
	"reflect"
	"strconv"
	"testing"

	"github.com/replworks/repl-cli/internal/fact"
	"github.com/replworks/repl-cli/internal/ledger"
	"github.com/replworks/repl-cli/internal/mark"
)

func TestEvaluateReportsEveryAbsentDocumentInOrder(t *testing.T) {
	facts := Facts{Documents: []Document{
		{Path: "AGENTS.md", Text: fact.Absent[string]()},
		{Path: ".replworks/PRODUCT_SPEC.md", Text: fact.Present("")},
		{Path: ".replworks/TECH_STACK.md", Text: fact.Absent[string]()},
		{Path: ".replworks/ARCHITECTURE.md", Text: fact.Present("# ARCHITECTURE.md")},
		{Path: ".replworks/TASKS.md", Text: fact.Absent[string]()},
	}}

	got := evaluateExcept(facts, RuleTasksRecognized)

	want := []Violation{
		{Rule: RuleDocumentsExist, Path: "AGENTS.md", Message: "document does not exist"},
		{Rule: RuleDocumentsExist, Path: ".replworks/TECH_STACK.md", Message: "document does not exist"},
		{Rule: RuleDocumentsExist, Path: ".replworks/TASKS.md", Message: "document does not exist"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestEvaluateDoesNotReportPresentOrFailedDocuments(t *testing.T) {
	facts := Facts{Documents: []Document{
		{Path: "AGENTS.md", Text: fact.Present("")},
		{Path: ".replworks/PRODUCT_SPEC.md", Text: fact.Failed[string](errors.New("permission denied"))},
	}}

	if got := evaluateExcept(facts, RuleTasksRecognized); len(got) != 0 {
		t.Fatalf("violations = %v, want none", got)
	}
}

func TestEvaluateWithoutDocuments(t *testing.T) {
	if got := evaluateExcept(Facts{}, RuleTasksRecognized); len(got) != 0 {
		t.Fatalf("violations = %v, want none", got)
	}
}

func TestEvaluateIsDeterministic(t *testing.T) {
	facts := Facts{Documents: []Document{
		{Path: "AGENTS.md", Text: fact.Absent[string]()},
		{Path: ".replworks/PRODUCT_SPEC.md", Text: fact.Absent[string]()},
		{Path: ".replworks/TECH_STACK.md", Text: fact.Absent[string]()},
		{Path: ".replworks/ARCHITECTURE.md", Text: fact.Absent[string]()},
		{Path: ".replworks/TASKS.md", Text: fact.Absent[string]()},
	}}

	first := evaluateExcept(facts, RuleTasksRecognized)
	second := evaluateExcept(facts, RuleTasksRecognized)

	if !reflect.DeepEqual(first, second) {
		t.Fatalf("violations differ across runs: %v and %v", first, second)
	}
}

func TestEvaluateReportsADifferentAgentsMD(t *testing.T) {
	tests := []struct {
		name   string
		agents fact.Fact[string]
		canon  fact.Fact[string]
		want   []Violation
	}{
		{
			name:   "different text",
			agents: fact.Present("# local\n"),
			canon:  fact.Present("# AGENTS.md\n"),
			want: []Violation{{
				Rule:    RuleAgentsCanonical,
				Path:    "AGENTS.md",
				Message: "AGENTS.md differs from the canonical AGENTS.md",
			}},
		},
		{
			name:   "different line endings",
			agents: fact.Present("# AGENTS.md\r\n"),
			canon:  fact.Present("# AGENTS.md\n"),
			want: []Violation{{
				Rule:    RuleAgentsCanonical,
				Path:    "AGENTS.md",
				Message: "AGENTS.md differs from the canonical AGENTS.md",
			}},
		},
		{
			name:   "different trailing whitespace",
			agents: fact.Present("# AGENTS.md \n"),
			canon:  fact.Present("# AGENTS.md\n"),
			want: []Violation{{
				Rule:    RuleAgentsCanonical,
				Path:    "AGENTS.md",
				Message: "AGENTS.md differs from the canonical AGENTS.md",
			}},
		},
		{
			name:   "identical text",
			agents: fact.Present("# AGENTS.md\n"),
			canon:  fact.Present("# AGENTS.md\n"),
		},
		{
			name:   "canonical text followed by a preserved block",
			agents: fact.Present("# AGENTS.md\n\n<laravel-boost-guidelines>\nrules\n</laravel-boost-guidelines>\n"),
			canon:  fact.Present("# AGENTS.md\n"),
		},
		{
			name:   "preserved block with a different canonical part",
			agents: fact.Present("# old\n\n<rules>\n</rules>\n"),
			canon:  fact.Present("# AGENTS.md\n"),
			want: []Violation{{
				Rule:    RuleAgentsCanonical,
				Path:    "AGENTS.md",
				Message: "AGENTS.md differs from the canonical AGENTS.md",
			}},
		},
		{
			name:   "unclosed block opening line",
			agents: fact.Present("# AGENTS.md\n\n<rules>\n"),
			canon:  fact.Present("# AGENTS.md\n"),
			want: []Violation{{
				Rule:    RuleAgentsCanonical,
				Path:    "AGENTS.md",
				Message: "AGENTS.md line 3 opens <rules> without a matching closing line; add the closing line or remove the block",
			}},
		},
		{
			name:   "absent AGENTS.md",
			agents: fact.Absent[string](),
			canon:  fact.Present("# AGENTS.md\n"),
		},
		{
			name:   "failed AGENTS.md",
			agents: fact.Failed[string](errors.New("permission denied")),
			canon:  fact.Present("# AGENTS.md\n"),
		},
		{
			name:   "failed canonical text",
			agents: fact.Present("# local\n"),
			canon:  fact.Failed[string](errors.New("unreachable")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evaluateExcept(Facts{Agents: tt.agents, Canonical: tt.canon}, RuleTasksRecognized)

			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("violations = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvaluateReportsTaskIDsMissingFromTheWorkingTree(t *testing.T) {
	facts := Facts{
		WorkingLedger: fact.Present(ledger.New("- [ ] T-001 first\n- [ ] T-003 third\n")),
		BaseLedger:    fact.Present(ledger.New("- [ ] T-001 first\n- [ ] T-002 second\n- [ ] T-003 third\n")),
	}

	got := evaluateExcept(facts, RuleTasksRecognized)

	want := []Violation{
		{Rule: RuleTaskIDsUnchanged, Path: ".replworks/TASKS.md", Message: "missing task ID T-002"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestEvaluateReportsDistinctBaseTaskIDsInBaseOrder(t *testing.T) {
	facts := Facts{
		WorkingLedger: fact.Present(ledger.New("")),
		BaseLedger:    fact.Present(ledger.New("- [ ] T-002 second\n- [ ] T-001 first\n- [ ] T-002 second again\n")),
	}

	got := evaluateExcept(facts, RuleTasksRecognized)

	want := []Violation{
		{Rule: RuleTaskIDsUnchanged, Path: ".replworks/TASKS.md", Message: "missing task ID T-002"},
		{Rule: RuleTaskIDsUnchanged, Path: ".replworks/TASKS.md", Message: "missing task ID T-001"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestEvaluateDoesNotReportTaskIDsForOtherLedgerStates(t *testing.T) {
	base := fact.Present(ledger.New("- [ ] T-001 first\n"))
	working := fact.Present(ledger.New("- [ ] T-001 first\n"))

	tests := []struct {
		name    string
		working fact.Fact[ledger.Ledger]
		base    fact.Fact[ledger.Ledger]
	}{
		{name: "same IDs", working: working, base: base},
		{name: "empty base", base: fact.Present(ledger.New("")), working: working},
		{name: "absent base", working: working, base: fact.Absent[ledger.Ledger]()},
		{name: "failed base", working: working, base: fact.Failed[ledger.Ledger](errors.New("unreachable"))},
		{name: "absent working ledger", working: fact.Absent[ledger.Ledger](), base: base},
		{name: "failed working ledger", working: fact.Failed[ledger.Ledger](errors.New("permission denied")), base: base},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evaluateExcept(Facts{WorkingLedger: tt.working, BaseLedger: tt.base}, RuleTasksRecognized)

			if len(got) != 0 {
				t.Fatalf("violations = %v, want none", got)
			}
		})
	}
}

func TestEvaluateReportsRulesInTheFixedOrder(t *testing.T) {
	facts := Facts{
		Documents: []Document{
			{Path: "AGENTS.md", Text: fact.Present("# local\n")},
			{Path: ".replworks/PRODUCT_SPEC.md", Text: fact.Absent[string]()},
		},
		Agents:        fact.Present("# local\n"),
		Canonical:     fact.Present("# AGENTS.md\n"),
		WorkingLedger: fact.Present(ledger.New("- [x] T-002 second\n- [x] T-003 third\n")),
		BaseLedger:    fact.Present(ledger.New("- [ ] T-001 first\n")),
		TasksText:     fact.Present("- [x] T-002 second\n- [x] T-003 third, ARCHITECTURE.md Purpose\n"),
		MarkLists: []MarkList{
			{Path: ".replworks/ARCHITECTURE.md", Marks: fact.Present([]mark.Mark{{Path: ".replworks/ARCHITECTURE.md", Line: 7, Title: "Purpose", End: 9}})},
		},
	}

	got := evaluateExcept(facts, RuleTasksRecognized)

	want := []Violation{
		{Rule: RuleDocumentsExist, Path: ".replworks/PRODUCT_SPEC.md", Message: "document does not exist"},
		{Rule: RuleTaskIDsUnchanged, Path: ".replworks/TASKS.md", Message: "missing task ID T-001"},
		{Rule: RuleSingleTaskCompletion, Path: ".replworks/TASKS.md", Message: "2 tasks are newly complete"},
		{Rule: RuleNoUnverified, Path: ".replworks/ARCHITECTURE.md", Message: "UNVERIFIED mark on line 7 is in scope of T-003"},
		{Rule: RuleAgentsCanonical, Path: "AGENTS.md", Message: "AGENTS.md differs from the canonical AGENTS.md"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestEvaluateReportsMoreThanOneNewlyCompleteTask(t *testing.T) {
	tests := []struct {
		name    string
		working string
		base    string
		want    []Violation
	}{
		{
			name:    "two newly complete",
			working: "- [x] T-001 first\n- [x] T-002 second\n",
			base:    "- [ ] T-001 first\n- [ ] T-002 second\n",
			want: []Violation{{
				Rule:    RuleSingleTaskCompletion,
				Path:    ".replworks/TASKS.md",
				Message: "2 tasks are newly complete",
			}},
		},
		{
			name:    "one newly complete",
			working: "- [x] T-001 first\n- [ ] T-002 second\n",
			base:    "- [ ] T-001 first\n- [ ] T-002 second\n",
		},
		{
			name:    "none newly complete",
			working: "- [x] T-001 first\n",
			base:    "- [x] T-001 first\n",
		},
		{
			name:    "complete on the base branch",
			working: "- [x] T-001 first\n- [x] T-002 second\n",
			base:    "- [x] T-001 first\n- [x] T-002 second\n",
		},
		{
			name:    "absent on the base branch",
			working: "- [x] T-001 first\n- [x] T-002 second\n",
			base:    "- [ ] T-002 second\n",
			want: []Violation{{
				Rule:    RuleSingleTaskCompletion,
				Path:    ".replworks/TASKS.md",
				Message: "2 tasks are newly complete",
			}},
		},
		{
			name:    "duplicate IDs in the working tree",
			working: "- [x] T-001 first\n- [x] T-001 first again\n",
			base:    "- [ ] T-001 first\n",
			want: []Violation{{
				Rule:    RuleSingleTaskCompletion,
				Path:    ".replworks/TASKS.md",
				Message: "2 tasks are newly complete",
			}},
		},
		{
			name:    "present but incomplete on the base branch",
			working: "- [x] T-002 second\n",
			base:    "- [ ] T-002 second\n",
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			facts := Facts{
				WorkingLedger: fact.Present(ledger.New(tt.working)),
				BaseLedger:    fact.Present(ledger.New(tt.base)),
			}

			got := evaluateExcept(facts, RuleTasksRecognized)

			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("violations = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvaluateCountsEveryCompleteTaskWithoutBaseTasks(t *testing.T) {
	tests := []struct {
		name    string
		working string
		want    bool
	}{
		{name: "two complete", working: "- [x] T-001 first\n- [x] T-002 second\n", want: true},
		{name: "one complete", working: "- [x] T-001 first\n", want: false},
		{name: "none complete", working: "- [ ] T-001 first\n- [ ] T-002 second\n", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			facts := Facts{
				WorkingLedger: fact.Present(ledger.New(tt.working)),
				BaseLedger:    fact.Absent[ledger.Ledger](),
			}

			got := evaluateExcept(facts, RuleTasksRecognized)

			if (len(got) == 1) != tt.want {
				t.Fatalf("violations = %v, want a violation: %v", got, tt.want)
			}
		})
	}
}

func TestEvaluateDoesNotReportNewlyCompleteForOtherLedgerStates(t *testing.T) {
	working := fact.Present(ledger.New("- [x] T-001 first\n- [x] T-002 second\n"))
	base := fact.Present(ledger.New("- [ ] T-001 first\n"))

	tests := []struct {
		name    string
		working fact.Fact[ledger.Ledger]
		base    fact.Fact[ledger.Ledger]
	}{
		{name: "failed base", working: working, base: fact.Failed[ledger.Ledger](errors.New("unreachable"))},
		{name: "absent working ledger", working: fact.Absent[ledger.Ledger](), base: base},
		{name: "failed working ledger", working: fact.Failed[ledger.Ledger](errors.New("permission denied")), base: base},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evaluateExcept(Facts{WorkingLedger: tt.working, BaseLedger: tt.base}, RuleTasksRecognized)

			if len(got) != 0 {
				t.Fatalf("violations = %v, want none", got)
			}
		})
	}
}

func TestEvaluateReportsNoUnverifiedMarksInScopeOfANewlyCompleteTask(t *testing.T) {
	productSpec := ".replworks/PRODUCT_SPEC.md"
	techStack := ".replworks/TECH_STACK.md"
	architecture := ".replworks/ARCHITECTURE.md"
	spec := "# Spec\n\n## Payments [UNVERIFIED]\n\n- FR-001: pay\n\n### Card [UNVERIFIED]\n\n- FR-002: card\n\n## Refunds [UNVERIFIED]\n\n- FR-003: refund\n- FR-004: other\n"
	specMarks := []mark.Mark{
		{Path: productSpec, Line: 3, Title: "Payments", End: 11},
		{Path: productSpec, Line: 7, Title: "Card", End: 11},
		{Path: productSpec, Line: 11, Title: "Refunds", End: 15},
	}
	stackMarks := []mark.Mark{
		{Path: techStack, Line: 5, Title: "3. Contracts", End: 9},
		{Path: techStack, Line: 9, Title: "Hosting", End: 12},
	}
	archMarks := []mark.Mark{{Path: architecture, Line: 4, Title: "C1. Server", End: 8}}

	tests := []struct {
		name  string
		tasks string
		want  []Violation
	}{
		{
			name:  "identifier defined in a nested marked section",
			tasks: "- [x] T-001 card\n  - Satisfies: FR-002\n",
			want: []Violation{
				{Rule: RuleNoUnverified, Path: productSpec, Message: "UNVERIFIED mark on line 3 is in scope of T-001"},
				{Rule: RuleNoUnverified, Path: productSpec, Message: "UNVERIFIED mark on line 7 is in scope of T-001"},
			},
		},
		{
			name:  "identifier inside a to range",
			tasks: "- [x] T-001 refunds\n  - Satisfies: FR-002 to FR-004\n",
			want: []Violation{
				{Rule: RuleNoUnverified, Path: productSpec, Message: "UNVERIFIED mark on line 3 is in scope of T-001"},
				{Rule: RuleNoUnverified, Path: productSpec, Message: "UNVERIFIED mark on line 7 is in scope of T-001"},
				{Rule: RuleNoUnverified, Path: productSpec, Message: "UNVERIFIED mark on line 11 is in scope of T-001"},
			},
		},
		{
			name:  "document file name and section title on one line",
			tasks: "- [x] T-001 contracts\n  - Conforms to TECH_STACK.md 3. Contracts\n",
			want: []Violation{
				{Rule: RuleNoUnverified, Path: techStack, Message: "UNVERIFIED mark on line 5 is in scope of T-001"},
			},
		},
		{
			name:  "file name and title on different lines",
			tasks: "- [x] T-001 hosting\n  - Conforms to TECH_STACK.md\n  - Hosting\n",
		},
		{
			name:  "title fenced in the excerpt",
			tasks: "- [x] T-001 hosting\n  ```\n  TECH_STACK.md Hosting\n  ```\n",
		},
		{
			name:  "unrelated identifier and section",
			tasks: "- [x] T-001 other\n  - Satisfies: FR-099; PRODUCT_SPEC.md Inputs\n",
		},
		{
			name:  "first newly complete task in ledger order",
			tasks: "- [ ] T-001 old\n- [x] T-002 server\n  - ARCHITECTURE.md C1. Server\n- [x] T-003 again\n  - C1\n",
			want: []Violation{
				{Rule: RuleNoUnverified, Path: architecture, Message: "UNVERIFIED mark on line 4 is in scope of T-002"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			facts := Facts{
				WorkingLedger: fact.Present(ledger.New(tt.tasks)),
				BaseLedger:    fact.Present(ledger.New("")),
				ProductSpec:   fact.Present(spec),
				Architecture:  fact.Absent[string](),
				TasksText:     fact.Present(tt.tasks),
				MarkLists: []MarkList{
					{Path: productSpec, Marks: fact.Present(specMarks)},
					{Path: techStack, Marks: fact.Present(stackMarks)},
					{Path: architecture, Marks: fact.Present(archMarks)},
				},
			}

			got := ruleViolations(evaluateExcept(facts, RuleTasksRecognized), RuleNoUnverified)

			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("violations = %v, want %v", got, tt.want)
			}
		})
	}
}

// ruleViolations keeps the violations of one rule.
func ruleViolations(violations []Violation, rule string) []Violation {
	var kept []Violation
	for _, v := range violations {
		if v.Rule == rule {
			kept = append(kept, v)
		}
	}
	return kept
}

func TestEvaluateDoesNotReportNoUnverifiedForOtherStates(t *testing.T) {
	architecture := ".replworks/ARCHITECTURE.md"
	marks := func() fact.Fact[[]mark.Mark] {
		return fact.Present([]mark.Mark{{Path: architecture, Line: 1}})
	}

	tests := []struct {
		name       string
		facts      Facts
		noReported bool
	}{
		{
			name: "no newly complete task",
			facts: Facts{
				WorkingLedger: fact.Present(ledger.New("- [x] T-001 first\n")),
				BaseLedger:    fact.Present(ledger.New("- [x] T-001 first\n")),
				MarkLists:     []MarkList{{Path: architecture, Marks: marks()}},
			},
		},
		{
			name: "failed working ledger",
			facts: Facts{
				WorkingLedger: fact.Failed[ledger.Ledger](errors.New("permission denied")),
				BaseLedger:    fact.Present(ledger.New("")),
				MarkLists:     []MarkList{{Path: architecture, Marks: marks()}},
			},
		},
		{
			name: "failed base ledger",
			facts: Facts{
				WorkingLedger: fact.Present(ledger.New("- [x] T-001 first\n")),
				BaseLedger:    fact.Failed[ledger.Ledger](errors.New("unreachable")),
				MarkLists:     []MarkList{{Path: architecture, Marks: marks()}},
			},
		},
		{
			name: "absent working ledger",
			facts: Facts{
				WorkingLedger: fact.Absent[ledger.Ledger](),
				BaseLedger:    fact.Present(ledger.New("")),
				MarkLists:     []MarkList{{Path: architecture, Marks: marks()}},
			},
		},
		{
			name: "failed mark list",
			facts: Facts{
				WorkingLedger: fact.Present(ledger.New("- [x] T-001 first\n")),
				BaseLedger:    fact.Present(ledger.New("")),
				MarkLists: []MarkList{
					{Path: architecture, Marks: fact.Failed[[]mark.Mark](errors.New("permission denied"))},
				},
			},
		},
		{
			name: "no mark list",
			facts: Facts{
				WorkingLedger: fact.Present(ledger.New("- [x] T-001 first\n")),
				BaseLedger:    fact.Present(ledger.New("")),
			},
		},
		{
			name: "absent mark lists",
			facts: Facts{
				WorkingLedger: fact.Present(ledger.New("- [x] T-001 first\n")),
				BaseLedger:    fact.Present(ledger.New("")),
				MarkLists: []MarkList{
					{Path: architecture, Marks: fact.Absent[[]mark.Mark]()},
					{Path: ".replworks/TECH_STACK.md", Marks: fact.Present([]mark.Mark{})},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evaluateExcept(tt.facts, RuleTasksRecognized)

			if len(got) != 0 {
				t.Fatalf("violations = %v, want none", got)
			}
		})
	}
}

func TestEvaluateReportsDuplicateDefinitions(t *testing.T) {
	facts := Facts{
		ProductSpec:  fact.Present("- FR-001: first\n- FR-002: second\n- FR-001: again\n- AC-052: one\n- AC-052: two\n"),
		Architecture: fact.Present("### C15. Skill Provider\n\nbody\n### C16. Other\n### C15. Duplicate\n"),
	}

	got := evaluateExcept(facts, RuleTasksRecognized)

	want := []Violation{
		{Rule: RuleDuplicateDefinition, Path: productSpecPath, Message: "identifier AC-052 is defined on lines 4, 5"},
		{Rule: RuleDuplicateDefinition, Path: productSpecPath, Message: "identifier FR-001 is defined on lines 1, 3"},
		{Rule: RuleDuplicateDefinition, Path: architecturePath, Message: "identifier C15 is defined on lines 1, 5"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestEvaluateIgnoresDefinitionsInsideFences(t *testing.T) {
	facts := Facts{
		ProductSpec:  fact.Present("- FR-001: one\n```\n- FR-001: fenced\n```\n- FR-001: two\n"),
		Architecture: fact.Present("```\n### C15. Fenced\n```\n### C15. One\n### C15. Two\n"),
	}

	got := evaluateExcept(facts, RuleTasksRecognized)

	want := []Violation{
		{Rule: RuleDuplicateDefinition, Path: productSpecPath, Message: "identifier FR-001 is defined on lines 1, 5"},
		{Rule: RuleDuplicateDefinition, Path: architecturePath, Message: "identifier C15 is defined on lines 4, 5"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestDuplicateDefinitionSkipsAbsentAndFailedDocuments(t *testing.T) {
	facts := Facts{
		ProductSpec:  fact.Absent[string](),
		Architecture: fact.Failed[string](errors.New("permission denied")),
	}

	if got := evaluateExcept(facts, RuleTasksRecognized); len(got) != 0 {
		t.Fatalf("violations = %v, want none", got)
	}
}

func TestEvaluateReportsDuplicateTaskIDs(t *testing.T) {
	facts := Facts{
		ProductSpec: fact.Present("- FR-001: one\n- FR-001: two\n"),
		TasksText: fact.Present("- [x] T-001 First\n- [ ] T-002 Second\n- [ ] T-001 Again\n" +
			"```\n- [ ] T-002 Fenced\n```\n- [X] T-003 Third\n- [ ] T-003 Third again\n- [ ] T-003 Third once more\n"),
	}

	got := evaluateExcept(facts, RuleTasksRecognized)

	want := []Violation{
		{Rule: RuleDuplicateDefinition, Path: productSpecPath, Message: "identifier FR-001 is defined on lines 1, 2"},
		{Rule: RuleDuplicateDefinition, Path: tasksPath, Message: "identifier T-001 is defined on lines 1, 3"},
		{Rule: RuleDuplicateDefinition, Path: tasksPath, Message: "identifier T-003 is defined on lines 7, 8, 9"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestDuplicateTaskIDsIgnoresNonTaskEntriesAndUniqueIDs(t *testing.T) {
	facts := Facts{
		TasksText: fact.Present("- [ ] T-001 One\n- [ ] T-002 Two\n- [ ] TASK-1 Not a T identifier\n- [ ] TASK-1 Again\n" +
			"Mentions T-001 in prose.\n  - [ ] T-001 indented\n"),
	}

	for _, v := range evaluateExcept(facts, RuleTasksRecognized) {
		if v.Rule == RuleDuplicateDefinition {
			t.Fatalf("violation = %v, want no duplicate-definition", v)
		}
	}
}

func TestDuplicateTaskIDsSkipsFailedTasks(t *testing.T) {
	facts := Facts{TasksText: fact.Failed[string](errors.New("permission denied"))}

	for _, v := range evaluateExcept(facts, RuleTasksRecognized) {
		if v.Rule == RuleDuplicateDefinition {
			t.Fatalf("violation = %v, want no duplicate-definition", v)
		}
	}
}

func TestEvaluateReportsUnresolvedReferences(t *testing.T) {
	facts := Facts{
		TasksText:    fact.Present("- [ ] T-001 references FR-999 and C99 and AC-999\n- [ ] T-002 references AC-001\n"),
		ProductSpec:  fact.Present("- AC-001: given\n"),
		Architecture: fact.Present("### C1. Command Interface\n"),
	}

	got := evaluateExcept(facts, RuleTasksRecognized)

	want := []Violation{
		{Rule: RuleUnresolvedReference, Path: tasksPath, Message: "identifier FR-999 is referenced but never defined (first appearance on line 1)"},
		{Rule: RuleUnresolvedReference, Path: tasksPath, Message: "identifier C99 is referenced but never defined (first appearance on line 1)"},
		{Rule: RuleUnresolvedReference, Path: tasksPath, Message: "identifier AC-999 is referenced but never defined (first appearance on line 1)"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestUnresolvedReferenceIgnoresReferencesInsideFences(t *testing.T) {
	facts := Facts{
		TasksText:    fact.Present("- [ ] T-001 plain\n```\n- [x] T-002 FR-999\n```\n- [ ] T-003 C99\n"),
		Architecture: fact.Present("### C1. Command Interface\n"),
	}

	got := evaluateExcept(facts, RuleTasksRecognized)

	if len(got) != 1 {
		t.Fatalf("violations = %v, want exactly one", got)
	}
	if got[0].Message != "identifier C99 is referenced but never defined (first appearance on line 5)" {
		t.Fatalf("message = %q", got[0].Message)
	}
}

func TestUnresolvedReferenceReportsAnIdentifierOnlyOnce(t *testing.T) {
	facts := Facts{
		TasksText: fact.Present("- [ ] T-001 FR-999\n- [ ] T-002 FR-999\n"),
	}

	got := evaluateExcept(facts, RuleTasksRecognized)

	if len(got) != 1 {
		t.Fatalf("violations = %v, want exactly one", got)
	}
	if got[0].Message != "identifier FR-999 is referenced but never defined (first appearance on line 1)" {
		t.Fatalf("message = %q", got[0].Message)
	}
}

func TestUnresolvedReferenceSkipsReferencesWhenDefiningDocumentIsAbsent(t *testing.T) {
	facts := Facts{
		TasksText:    fact.Present("- [ ] T-001 FR-999 C99\n"),
		ProductSpec:  fact.Absent[string](),
		Architecture: fact.Present("### C1. Command Interface\n"),
	}

	got := evaluateExcept(facts, RuleTasksRecognized)

	want := []Violation{
		{Rule: RuleUnresolvedReference, Path: tasksPath, Message: "identifier C99 is referenced but never defined (first appearance on line 1)"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestUnresolvedReferenceSkipsReferencesWhenDefiningDocumentIsFailed(t *testing.T) {
	facts := Facts{
		TasksText:   fact.Present("- [ ] T-001 FR-999 C99\n"),
		ProductSpec: fact.Failed[string](errors.New("permission denied")),
	}

	got := evaluateExcept(facts, RuleTasksRecognized)

	want := []Violation{
		{Rule: RuleUnresolvedReference, Path: tasksPath, Message: "identifier C99 is referenced but never defined (first appearance on line 1)"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestUnresolvedReferenceRejectsIdentifiersAttachedToWords(t *testing.T) {
	facts := Facts{
		TasksText:    fact.Present("- [ ] T-001 XFR-999 A-C-1 C10abc\n"),
		ProductSpec:  fact.Present("- FR-999: given\n"),
		Architecture: fact.Present("### C10. Command Interface\n"),
	}

	if got := evaluateExcept(facts, RuleTasksRecognized); len(got) != 0 {
		t.Fatalf("violations = %v, want none", got)
	}
}

func TestUnresolvedReferenceWithAbsentTasksProducesNothing(t *testing.T) {
	facts := Facts{
		TasksText: fact.Absent[string](),
	}

	if got := evaluateExcept(facts, RuleTasksRecognized); len(got) != 0 {
		t.Fatalf("violations = %v, want none", got)
	}
}

// AC-091: indented, UF, and SCR definitions resolve references.
func TestUnresolvedReferenceResolvesNestedScreensAndFlows(t *testing.T) {
	facts := Facts{
		TasksText:   fact.Present("- [ ] T-001 references SCR-004, SCR-001B, EL-142, UF-001, and SCR-009\n"),
		ProductSpec: fact.Present("### SCR-004 - Detail\n    - EL-142: control\n- UF-001 Deploy: steps\n### SCR-001B - Sign up\n"),
	}

	got := evaluateExcept(facts, RuleTasksRecognized)

	want := []Violation{
		{Rule: RuleUnresolvedReference, Path: tasksPath, Message: "identifier SCR-009 is referenced but never defined (first appearance on line 1)"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

// evaluateExcept evaluates facts and drops the violations of rule, for tests
// whose fixtures are not meant to exercise that rule.
func evaluateExcept(facts Facts, rule string) []Violation {
	var kept []Violation
	for _, violation := range (Evaluator{}).Evaluate(facts) {
		if violation.Rule != rule {
			kept = append(kept, violation)
		}
	}

	return kept
}

// onlyRule evaluates facts and keeps the violations of rule.
func onlyRule(facts Facts, rule string) []Violation {
	var kept []Violation
	for _, violation := range (Evaluator{}).Evaluate(facts) {
		if violation.Rule == rule {
			kept = append(kept, violation)
		}
	}

	return kept
}

func TestTasksRecognizedReportsATasksFileWithoutTasks(t *testing.T) {
	facts := Facts{WorkingLedger: fact.Present(ledger.New("# TASKS.md\n\n* [ ] T-001 Build\n"))}

	got := onlyRule(facts, RuleTasksRecognized)
	want := []Violation{{Rule: RuleTasksRecognized, Path: ".replworks/TASKS.md", Message: "no task entry is recognized"}}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestTasksRecognizedSkipsTasksFilesWithTasksAndOtherLedgerStates(t *testing.T) {
	for name, working := range map[string]fact.Fact[ledger.Ledger]{
		"with a task": fact.Present(ledger.New("- [ ] T-001 Build\n")),
		"absent":      fact.Absent[ledger.Ledger](),
		"failed":      fact.Failed[ledger.Ledger](errors.New("permission denied")),
	} {
		if got := onlyRule(Facts{WorkingLedger: working}, RuleTasksRecognized); len(got) != 0 {
			t.Fatalf("%s: violations = %v, want none", name, got)
		}
	}
}

func TestTaskEntryFormReportsNearEntriesAndNonTaskIDs(t *testing.T) {
	text := "# TASKS.md\n" +
		"- [x]T-001 Build\n" +
		"- [ ] TASK-1 Build\n" +
		"* [ ] T-002 Build\n" +
		"-[ ] T-003 Build\n" +
		"- [y] T-004 Build\n" +
		"- [ ] T-005 Build\n" +
		"  - [ ] nested checklist item\n" +
		"- plain item [link]\n"
	facts := Facts{TasksText: fact.Present(text)}

	got := onlyRule(facts, RuleTaskEntryForm)
	want := []Violation{
		{Rule: RuleTaskEntryForm, Path: ".replworks/TASKS.md", Message: `line 2 looks like a task but is not a task entry (expected "- [ ] T-<number> <title>")`},
		{Rule: RuleTaskEntryForm, Path: ".replworks/TASKS.md", Message: "task ID TASK-1 on line 3 is not of the form T-<number>"},
		{Rule: RuleTaskEntryForm, Path: ".replworks/TASKS.md", Message: `line 4 looks like a task but is not a task entry (expected "- [ ] T-<number> <title>")`},
		{Rule: RuleTaskEntryForm, Path: ".replworks/TASKS.md", Message: `line 5 looks like a task but is not a task entry (expected "- [ ] T-<number> <title>")`},
		{Rule: RuleTaskEntryForm, Path: ".replworks/TASKS.md", Message: `line 6 looks like a task but is not a task entry (expected "- [ ] T-<number> <title>")`},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestTaskEntryFormIgnoresFencesAndOtherTextStates(t *testing.T) {
	fenced := Facts{TasksText: fact.Present("```\n- [x]T-001 Build\n```\n- [ ] T-001 Build\n")}
	if got := onlyRule(fenced, RuleTaskEntryForm); len(got) != 0 {
		t.Fatalf("fenced: violations = %v, want none", got)
	}

	for name, text := range map[string]fact.Fact[string]{
		"absent": fact.Absent[string](),
		"failed": fact.Failed[string](errors.New("permission denied")),
	} {
		if got := onlyRule(Facts{TasksText: text}, RuleTaskEntryForm); len(got) != 0 {
			t.Fatalf("%s: violations = %v, want none", name, got)
		}
	}
}

func TestDefinitionFormReportsMalformedDefinitionLines(t *testing.T) {
	spec := "# PRODUCT_SPEC.md\n" +
		"- **FR-001**: bold identifier\n" +
		"## FR-002 Heading\n" +
		"FR-003: no list marker\n" +
		"* AC-001. star marker\n" +
		"- `EL-001`: backticked\n" +
		"### SCR-001A: heading with colon\n" +
		"- FR-004: valid\n" +
		"  - EL-002: valid indented\n" +
		"- UF-001 valid flow\n" +
		"### SCR-002 Valid screen\n" +
		"- FR-005 through FR-006 are a range\n" +
		"## FR-0071 not an identifier\n" +
		"- C3: not defined here\n" +
		"```\n## FR-008 fenced\n```\n"
	architecture := "# ARCHITECTURE.md\n" +
		"## C3 Rule Evaluator\n" +
		"### C4: Wrong punctuation\n" +
		"- **AR-01**: bold rule\n" +
		"### C5. Valid component\n" +
		"- AR-02: valid rule\n" +
		"- C5 reads C6\n"
	facts := Facts{ProductSpec: fact.Present(spec), Architecture: fact.Present(architecture)}

	got := onlyRule(facts, RuleDefinitionForm)
	message := func(id string, line int) string {
		return "identifier " + id + " on line " + itoa(line) + " is not written as a definition line"
	}
	want := []Violation{
		{Rule: RuleDefinitionForm, Path: ".replworks/PRODUCT_SPEC.md", Message: message("FR-001", 2)},
		{Rule: RuleDefinitionForm, Path: ".replworks/PRODUCT_SPEC.md", Message: message("FR-002", 3)},
		{Rule: RuleDefinitionForm, Path: ".replworks/PRODUCT_SPEC.md", Message: message("FR-003", 4)},
		{Rule: RuleDefinitionForm, Path: ".replworks/PRODUCT_SPEC.md", Message: message("AC-001", 5)},
		{Rule: RuleDefinitionForm, Path: ".replworks/PRODUCT_SPEC.md", Message: message("EL-001", 6)},
		{Rule: RuleDefinitionForm, Path: ".replworks/PRODUCT_SPEC.md", Message: message("SCR-001A", 7)},
		{Rule: RuleDefinitionForm, Path: ".replworks/ARCHITECTURE.md", Message: message("C3", 2)},
		{Rule: RuleDefinitionForm, Path: ".replworks/ARCHITECTURE.md", Message: message("C4", 3)},
		{Rule: RuleDefinitionForm, Path: ".replworks/ARCHITECTURE.md", Message: message("AR-01", 4)},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestDefinitionFormSkipsAbsentAndFailedDocuments(t *testing.T) {
	facts := Facts{
		ProductSpec:  fact.Absent[string](),
		Architecture: fact.Failed[string](errors.New("permission denied")),
	}

	if got := onlyRule(facts, RuleDefinitionForm); len(got) != 0 {
		t.Fatalf("violations = %v, want none", got)
	}
}

func TestEvaluateReportsTheNewRulesAfterUnresolvedReference(t *testing.T) {
	tasks := "- [ ] TASK-1 references FR-999\n"
	facts := Facts{
		WorkingLedger: fact.Present(ledger.New("")),
		BaseLedger:    fact.Absent[ledger.Ledger](),
		ProductSpec:   fact.Present("## FR-001 Heading\n"),
		Architecture:  fact.Absent[string](),
		TasksText:     fact.Present(tasks),
	}

	var got []string
	for _, violation := range (Evaluator{}).Evaluate(facts) {
		got = append(got, violation.Rule)
	}
	want := []string{RuleUnresolvedReference, RuleTasksRecognized, RuleTaskEntryForm, RuleDefinitionForm}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("rules = %v, want %v", got, want)
	}
}

func itoa(number int) string {
	return strconv.Itoa(number)
}
