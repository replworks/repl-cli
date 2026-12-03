package command

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/replworks/repl-cli/internal/definition"
	"github.com/replworks/repl-cli/internal/nextproject"
	"github.com/replworks/repl-cli/internal/taskproject"
	"github.com/replworks/repl-cli/internal/workspace"
)

func (r *runner) newTaskCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "task <task ID>",
		Short: "Show a task and the definitions it references",
		Long:  "task prints the given task in .replworks/TASKS.md, whatever its completion state, and the definition excerpt of each identifier it references.",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			id, argErr := taskIdentifier(args)
			if argErr != nil {
				// ERR-013: no file is read.
				r.status = renderTask(cmd, nextproject.Outcome{Errors: []error{argErr}})
				return nil
			}

			dir, err := r.projectDir()
			if err != nil {
				return err
			}

			outcome := taskproject.Coordinator{Workspace: workspace.New(dir)}.Run(id)
			r.status = renderTask(cmd, outcome)

			return nil
		},
	}
}

func taskIdentifier(args []string) (string, error) {
	switch {
	case len(args) == 0:
		return "", errors.New("task requires one task ID")
	case len(args) > 1:
		return "", fmt.Errorf("task requires one task ID, got %d arguments", len(args))
	case !strings.HasPrefix(args[0], "T-") || !definition.Valid(args[0]):
		return "", fmt.Errorf("not a task ID: %q", args[0])
	}

	return args[0], nil
}

func renderTask(cmd *cobra.Command, outcome nextproject.Outcome) int {
	code := 0
	switch {
	case len(outcome.Errors) > 0:
		code = 2
	case outcome.Task == nil:
		code = 1
	}

	if jsonRequested(cmd) {
		if !encodeNext(cmd, outcome) {
			return 2
		}
		return code
	}

	out := cmd.OutOrStdout()
	if outcome.Task != nil {
		renderExcerpt(out, *outcome.Task)
	}
	renderExcerpts(out, outcome.Definitions)
	renderMissing(out, outcome.Missing)
	for _, err := range outcome.Errors {
		_, _ = fmt.Fprintln(out, errorLine(err))
	}

	return code
}
