// Package shell is the outbound adapter that runs task commands through the
// system shell.
package shell

import (
	"errors"
	"os/exec"

	"github.com/ekkert/utilitas/internal/task"
)

// Runner runs commands with "sh -c", capturing combined output and exit code.
type Runner struct{}

// Run executes command in workdir and returns its result. A non-zero exit is
// reported in the result; only a failure to execute returns an error.
func (Runner) Run(workdir, command string) (task.Result, error) {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = workdir

	output, err := cmd.CombinedOutput()
	if err == nil {
		return task.Result{ExitCode: 0, Output: string(output)}, nil
	}

	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return task.Result{ExitCode: exitErr.ExitCode(), Output: string(output)}, nil
	}
	return task.Result{}, err
}
