package task_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

// barrierRunner blocks each task until released, so the test can observe how
// many tasks are in flight at once.
type barrierRunner struct {
	started chan string
	release chan struct{}
	mu      sync.Mutex
	current int
	max     int
}

func (r *barrierRunner) Run(_ context.Context, workdir, _ string) (task.Result, error) {
	r.mu.Lock()
	r.current++
	if r.current > r.max {
		r.max = r.current
	}
	r.mu.Unlock()

	r.started <- workdir
	<-r.release

	r.mu.Lock()
	r.current--
	r.mu.Unlock()
	return task.Result{}, nil
}

func TestIndependentProjectsRunInParallel(t *testing.T) {
	projects := []project.Project{
		{Name: "a", Root: "a", Language: project.Go},
		{Name: "b", Root: "b", Language: project.Go},
	}
	g, err := graph.Build(projects)
	require.NoError(t, err)

	runner := &barrierRunner{started: make(chan string, 2), release: make(chan struct{})}
	done := make(chan struct{})
	go func() {
		task.Run(context.Background(), task.RunRequest{Runner: runner, Graph: g, Projects: projects, Task: "build", Limit: 2})
		close(done)
	}()

	// Both independent tasks must start before either is released. If execution
	// were sequential, the second start would never arrive.
	awaitStart(t, runner.started)
	awaitStart(t, runner.started)
	close(runner.release)
	<-done

	runner.mu.Lock()
	defer runner.mu.Unlock()
	assert.GreaterOrEqual(t, runner.max, 2, "max concurrency should be at least 2")
}

func awaitStart(t *testing.T, started chan string) {
	t.Helper()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		require.Fail(t, "a task never started; execution was not parallel")
	}
}
