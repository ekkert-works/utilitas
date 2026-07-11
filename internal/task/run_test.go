package task_test

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

type recordingRunner struct {
	mu    sync.Mutex
	order []string
}

func (r *recordingRunner) Run(_ context.Context, workdir, _ string) (task.Result, error) {
	r.mu.Lock()
	r.order = append(r.order, workdir)
	r.mu.Unlock()
	return task.Result{ExitCode: 0}, nil
}

func TestRunsInTopologicalOrder(t *testing.T) {
	// web depends on api, api depends on db.
	projects := []project.Project{
		{Name: "web", Root: "web", Language: project.Go, DependsOn: []string{"api"}},
		{Name: "api", Root: "api", Language: project.Go, DependsOn: []string{"db"}},
		{Name: "db", Root: "db", Language: project.Go},
	}
	g, err := graph.Build(projects)
	require.NoError(t, err)

	runner := &recordingRunner{}
	results := task.Run(context.Background(), task.RunRequest{Runner: runner, Graph: g, Projects: projects, Task: "build", Limit: 4})

	require.Len(t, results, 3)
	want := []string{"db", "api", "web"}
	assert.Equal(t, want, runner.order, "run order should be dependency-first")
}
