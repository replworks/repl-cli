// Package nextproject prints the next task and the definitions it references.
package nextproject

import (
	"fmt"

	"github.com/replworks/repl-cli/internal/definition"
	"github.com/replworks/repl-cli/internal/fact"
	"github.com/replworks/repl-cli/internal/ledger"
	"github.com/replworks/repl-cli/internal/showproject"
	"github.com/replworks/repl-cli/internal/workspace"
)

type Outcome struct {
	Task        *definition.Excerpt
	Definitions []definition.Excerpt
	Missing     []string
	Errors      []error
}

type Coordinator struct {
	Workspace workspace.Workspace
}

func (c Coordinator) Run() Outcome {
	tasks := c.Workspace.ReadText(definition.TasksPath)
	if tasks.IsAbsent() {
		return Outcome{Errors: []error{fmt.Errorf("%s does not exist", definition.TasksPath)}}
	}
	if tasks.IsFailed() {
		return Outcome{Errors: []error{tasks.Reason()}}
	}

	id := ledger.New(tasks.Value()).FirstIncompleteID
	if id == "" {
		return Outcome{}
	}
	task, _ := definition.FindTask(id, tasks.Value())

	return Expand(c.Workspace, tasks, task)
}

// Expand resolves the References and Section References of a task excerpt.
// tasks is the TASKS.md fact the task was read from; it is not read again.
func Expand(ws workspace.Workspace, tasks fact.Fact[string], task definition.Excerpt) Outcome {
	id := task.ID
	outcome := Outcome{Task: &task}

	needed := map[string]bool{}
	for _, ref := range definition.References(task.Text(), id, nil) {
		if path := definition.DocumentOf(ref); path != definition.TasksPath {
			needed[path] = true
		}
	}
	sections := definition.SectionReferences(task.Text())
	if len(sections) > 0 {
		needed[definition.ArchitecturePath] = true
	}
	docs, errs := showproject.ReadDocuments(ws, needed)
	docs[definition.TasksPath] = tasks
	outcome.Errors = errs

	for _, ref := range definition.References(task.Text(), id, presentTexts(docs)) {
		excerpt, found, known := showproject.Lookup(ref, docs)
		switch {
		case found:
			outcome.Definitions = append(outcome.Definitions, excerpt)
		case known:
			outcome.Missing = append(outcome.Missing, ref)
		}
	}

	// FR-078: quoted ARCHITECTURE.md section titles; a text matching no heading is not a reference.
	if architecture, ok := docs[definition.ArchitecturePath]; ok && architecture.IsPresent() {
		for _, title := range sections {
			if excerpt, found := definition.FindSection(title, architecture.Value()); found {
				outcome.Definitions = append(outcome.Definitions, excerpt)
			}
		}
	}

	return outcome
}

func presentTexts(docs map[string]fact.Fact[string]) map[string]string {
	texts := map[string]string{}
	for path, text := range docs {
		if text.IsPresent() {
			texts[path] = text.Value()
		}
	}

	return texts
}
