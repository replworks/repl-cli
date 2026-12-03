// Package taskproject prints a given task and the definitions it references.
package taskproject

import (
	"fmt"

	"github.com/replworks/repl-cli/internal/definition"
	"github.com/replworks/repl-cli/internal/nextproject"
	"github.com/replworks/repl-cli/internal/workspace"
)

type Coordinator struct {
	Workspace workspace.Workspace
}

// Run returns the given task, whatever its completion state, and the
// definitions it references. id must already be a valid task ID.
func (c Coordinator) Run(id string) nextproject.Outcome {
	tasks := c.Workspace.ReadText(definition.TasksPath)
	if tasks.IsAbsent() {
		return nextproject.Outcome{Errors: []error{fmt.Errorf("%s does not exist", definition.TasksPath)}}
	}
	if tasks.IsFailed() {
		return nextproject.Outcome{Errors: []error{tasks.Reason()}}
	}

	task, found := definition.FindTask(id, tasks.Value())
	if !found {
		return nextproject.Outcome{Missing: []string{id}}
	}

	return nextproject.Expand(c.Workspace, tasks, task)
}
