// Package shell is the outbound adapter that runs task commands through the
// system shell.
package shell

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"syscall"
	"time"

	"github.com/ekkert/utilitas/internal/task"
)

// killGrace bounds how long Run waits for output after the process group is
// killed, so a lingering grandchild holding the pipe cannot block forever.
const killGrace = 5 * time.Second

// Runner runs commands with "sh -c", capturing combined output and exit code.
type Runner struct{}

// Run executes command in workdir and returns its result. A non-zero exit is
// reported in the result; only a failure to execute returns an error.
func (r Runner) Run(ctx context.Context, workdir, command string) (task.Result, error) {
	return r.RunStreamed(ctx, workdir, command, nil)
}

// RunStreamed executes command in workdir, writing its combined output to out as
// it is produced when out is non-nil, while also capturing it in the result so
// it can be cached and replayed. A non-zero exit is reported in the result; only
// a failure to execute returns an error.
func (Runner) RunStreamed(ctx context.Context, workdir, command string, out io.Writer) (task.Result, error) {
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = workdir

	// Run sh in its own process group so cancellation kills the commands it
	// spawns, not just sh. Without this, a child like "sleep" is orphaned and
	// keeps the output pipe open, so the wait blocks until it exits.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = killGrace

	var captured bytes.Buffer
	sink := io.Writer(&captured)
	if out != nil {
		sink = io.MultiWriter(out, &captured)
	}
	cmd.Stdout = sink
	cmd.Stderr = sink

	err := cmd.Run()
	if err == nil {
		return task.Result{ExitCode: 0, Output: captured.String()}, nil
	}

	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return task.Result{ExitCode: exitErr.ExitCode(), Output: captured.String()}, nil
	}
	return task.Result{}, err
}
