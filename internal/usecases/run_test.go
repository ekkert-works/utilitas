package usecases_test

import (
	"context"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/task"
	"github.com/ekkert/utilitas/internal/usecases"
)

type okRunner struct {
	mu    sync.Mutex
	calls int
}

func (r *okRunner) Run(_ context.Context, _, _ string) (task.Result, error) {
	r.mu.Lock()
	r.calls++
	r.mu.Unlock()
	return task.Result{ExitCode: 0, Output: "ok"}, nil
}

type memCache struct {
	mu sync.Mutex
	m  map[string]task.Result
}

func newMemCache() *memCache {
	return &memCache{m: map[string]task.Result{}}
}

func (c *memCache) Get(key string) (task.Result, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, ok := c.m[key]
	return r, ok
}

func (c *memCache) Put(key string, result task.Result) error {
	c.mu.Lock()
	c.m[key] = result
	c.mu.Unlock()
	return nil
}

func affectedWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"db/go.mod":  &fstest.MapFile{Data: []byte("module example.com/db\n")},
		"api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n\nrequire example.com/db v0.0.0\n")},
		"web/go.mod": &fstest.MapFile{Data: []byte("module example.com/web\n\nrequire example.com/api v0.0.0\n")},
	}
}

// TestRunComposesAffectedProjectsAndReportsResults drives the run use case over a
// db <- api <- web chain: a change under db affects all three, and the use case
// returns one result per affected project.
func TestRunComposesAffectedProjectsAndReportsResults(t *testing.T) {
	results, err := usecases.Run(context.Background(), usecases.RunInput{
		FS:           affectedWorkspace(),
		ChangedFiles: []string{"db/schema.sql"},
		Runner:       &okRunner{},
		Cache:        newMemCache(),
		Task:         "build",
		Limit:        4,
		IncludeAll:   true,
	})
	require.NoError(t, err)

	exitByProject := map[string]int{}
	for _, r := range results {
		exitByProject[r.Project.Name] = r.Result.ExitCode
	}
	for _, name := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		assert.Containsf(t, exitByProject, name, "results missing affected project %q", name)
	}
}
