package rule

import (
	"errors"
	"reflect"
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

	got := Evaluator{}.Evaluate(facts)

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

	if got := (Evaluator{}).Evaluate(facts); len(got) != 0 {
		t.Fatalf("violations = %v, want none", got)
	}
}

func TestEvaluateWithoutDocuments(t *testing.T) {
	if got := (Evaluator{}).Evaluate(Facts{}); len(got) != 0 {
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

	first := Evaluator{}.Evaluate(facts)
	second := Evaluator{}.Evaluate(facts)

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
			got := Evaluator{}.Evaluate(Facts{Agents: tt.agents, Canonical: tt.canon})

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

	got := Evaluator{}.Evaluate(facts)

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

	got := Evaluator{}.Evaluate(facts)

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
			got := Evaluator{}.Evaluate(Facts{WorkingLedger: tt.working, BaseLedger: tt.base})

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
		MarkLists: []MarkList{
			{Path: ".replworks/ARCHITECTURE.md", Marks: fact.Present([]mark.Mark{{Path: ".replworks/ARCHITECTURE.md", Line: 7}})},
		},
	}

	got := Evaluator{}.Evaluate(facts)

	want := []Violation{
		{Rule: RuleDocumentsExist, Path: ".replworks/PRODUCT_SPEC.md", Message: "document does not exist"},
		{Rule: RuleTaskIDsUnchanged, Path: ".replworks/TASKS.md", Message: "missing task ID T-001"},
		{Rule: RuleSingleTaskCompletion, Path: ".replworks/TASKS.md", Message: "2 tasks are newly complete"},
		{Rule: RuleNoUnverified, Path: ".replworks/ARCHITECTURE.md", Message: "UNVERIFIED mark on line 7"},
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

			got := Evaluator{}.Evaluate(facts)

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

			got := Evaluator{}.Evaluate(facts)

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
			got := Evaluator{}.Evaluate(Facts{WorkingLedger: tt.working, BaseLedger: tt.base})

			if len(got) != 0 {
				t.Fatalf("violations = %v, want none", got)
			}
		})
	}
}

func TestEvaluateReportsNoUnverifiedMarks(t *testing.T) {
	architecture := ".replworks/ARCHITECTURE.md"
	facts := Facts{
		WorkingLedger: fact.Present(ledger.New("- [x] T-001 first\n")),
		BaseLedger:    fact.Present(ledger.New("- [ ] T-001 first\n")),
		MarkLists: []MarkList{
			{Path: ".replworks/PRODUCT_SPEC.md", Marks: fact.Present([]mark.Mark{})},
			{Path: architecture, Marks: fact.Present([]mark.Mark{{Path: architecture, Line: 12}})},
		},
	}

	got := Evaluator{}.Evaluate(facts)

	want := []Violation{
		{Rule: RuleNoUnverified, Path: architecture, Message: "UNVERIFIED mark on line 12"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}

func TestEvaluateReportsOneViolationPerMark(t *testing.T) {
	productSpec := ".replworks/PRODUCT_SPEC.md"
	techStack := ".replworks/TECH_STACK.md"
	facts := Facts{
		WorkingLedger: fact.Present(ledger.New("- [x] T-001 first\n")),
		BaseLedger:    fact.Present(ledger.New("- [ ] T-001 first\n")),
		MarkLists: []MarkList{
			{Path: productSpec, Marks: fact.Present([]mark.Mark{
				{Path: productSpec, Line: 3},
				{Path: productSpec, Line: 3},
				{Path: productSpec, Line: 27},
			})},
			{Path: techStack, Marks: fact.Present([]mark.Mark{{Path: techStack, Line: 5}})},
		},
	}

	got := Evaluator{}.Evaluate(facts)

	want := []Violation{
		{Rule: RuleNoUnverified, Path: productSpec, Message: "UNVERIFIED mark on line 3"},
		{Rule: RuleNoUnverified, Path: productSpec, Message: "UNVERIFIED mark on line 3"},
		{Rule: RuleNoUnverified, Path: productSpec, Message: "UNVERIFIED mark on line 27"},
		{Rule: RuleNoUnverified, Path: techStack, Message: "UNVERIFIED mark on line 5"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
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
			got := Evaluator{}.Evaluate(tt.facts)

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

	got := Evaluator{}.Evaluate(facts)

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

	got := Evaluator{}.Evaluate(facts)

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

	if got := (Evaluator{}).Evaluate(facts); len(got) != 0 {
		t.Fatalf("violations = %v, want none", got)
	}
}

func TestEvaluateReportsUnresolvedReferences(t *testing.T) {
	facts := Facts{
		TasksText:    fact.Present("- [ ] T-001 references FR-999 and C99 and AC-999\n- [ ] T-002 references AC-001\n"),
		ProductSpec:  fact.Present("- AC-001: given\n"),
		Architecture: fact.Present("### C1. Command Interface\n"),
	}

	got := Evaluator{}.Evaluate(facts)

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

	got := Evaluator{}.Evaluate(facts)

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

	got := Evaluator{}.Evaluate(facts)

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

	got := Evaluator{}.Evaluate(facts)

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

	got := Evaluator{}.Evaluate(facts)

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

	if got := (Evaluator{}).Evaluate(facts); len(got) != 0 {
		t.Fatalf("violations = %v, want none", got)
	}
}

func TestUnresolvedReferenceWithAbsentTasksProducesNothing(t *testing.T) {
	facts := Facts{
		TasksText: fact.Absent[string](),
	}

	if got := (Evaluator{}).Evaluate(facts); len(got) != 0 {
		t.Fatalf("violations = %v, want none", got)
	}
}

// AC-091: indented, UF, and SCR definitions resolve references.
func TestUnresolvedReferenceResolvesNestedScreensAndFlows(t *testing.T) {
	facts := Facts{
		TasksText:   fact.Present("- [ ] T-001 references SCR-004, SCR-001B, EL-142, UF-001, and SCR-009\n"),
		ProductSpec: fact.Present("### SCR-004 - Detail\n    - EL-142: control\n- UF-001 Deploy: steps\n### SCR-001B - Sign up\n"),
	}

	got := Evaluator{}.Evaluate(facts)

	want := []Violation{
		{Rule: RuleUnresolvedReference, Path: tasksPath, Message: "identifier SCR-009 is referenced but never defined (first appearance on line 1)"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("violations = %v, want %v", got, want)
	}
}
