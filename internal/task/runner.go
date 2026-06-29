package task

import (
	"context"
	"fmt"

	"github.com/ekkert/utilitas/internal/project"
)

// Result is the outcome of running a task command.
type Result struct {
	ExitCode int
	Output   string
}

// Runner runs a command in a working directory and reports its result. It is an
// outbound port: the domain depends on it, an adapter implements it. A command
// that runs and exits non-zero is a Result with a non-zero ExitCode, not an
// error; an error means the command could not be executed at all. Cancelling the
// context stops a running command and is reported as an error.
type Runner interface {
	Run(ctx context.Context, workdir, command string) (Result, error)
}

// RunProjectTask resolves the named task for the project and runs it in the
// project's root via the runner. It errors when the project has no such task.
func RunProjectTask(ctx context.Context, runner Runner, p project.Project, taskName string) (Result, error) {
	command, ok := ResolveCommand(p, taskName)
	if !ok {
		return Result{}, fmt.Errorf("project %q has no task %q", p.Name, taskName)
	}
	return runner.Run(ctx, p.Root, command)
}
