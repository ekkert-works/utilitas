package task_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

// blockingRunner models a task that runs longer than the timeout: it waits for
// its context to be cancelled. The fallback returns success if the context is
// never cancelled, so the test fails fast instead of hanging.
type blockingRunner struct{}

func (blockingRunner) Run(ctx context.Context, _, _ string) (task.Result, error) {
	select {
	case <-ctx.Done():
		return task.Result{}, ctx.Err()
	case <-time.After(2 * time.Second):
		return task.Result{ExitCode: 0, Output: "ran to completion"}, nil
	}
}

func TestTaskExceedingTimeoutIsCancelled(t *testing.T) {
	projects := []project.Project{{Name: "api", Root: "api", Language: project.Go}}
	g, err := graph.Build(projects)
	require.NoError(t, err)

	results := task.Run(context.Background(), task.RunRequest{
		Runner:   blockingRunner{},
		Graph:    g,
		Projects: projects,
		Task:     "build",
		Limit:    1,
		Timeout:  10 * time.Millisecond,
	})

	require.ErrorIs(t, results[0].Err, context.DeadlineExceeded)
}
