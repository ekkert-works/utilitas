package task_test

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

type fakeCache struct {
	entries map[string]task.Result
	puts    map[string]task.Result
}

func (c *fakeCache) Get(key string) (task.Result, bool) {
	r, ok := c.entries[key]
	return r, ok
}

func (c *fakeCache) Put(key string, result task.Result) error {
	c.puts[key] = result
	return nil
}

type countingRunner struct {
	calls int
}

func (r *countingRunner) Run(_ context.Context, _, _ string) (task.Result, error) {
	r.calls++
	return task.Result{ExitCode: 0, Output: "ran"}, nil
}

func singleProject(t *testing.T) (*graph.Graph, []project.Project) {
	t.Helper()
	projects := []project.Project{{Name: "api", Root: "api", Language: project.Go}}
	g, err := graph.Build(projects)
	require.NoError(t, err)
	return g, projects
}

func TestCacheHitSkipsExecutionAndReplaysOutput(t *testing.T) {
	g, projects := singleProject(t)
	runner := &countingRunner{}
	cache := &fakeCache{
		entries: map[string]task.Result{"KEY1": {ExitCode: 0, Output: "cached output"}},
		puts:    map[string]task.Result{},
	}

	results := task.Run(context.Background(), task.RunRequest{
		Runner:   runner,
		Graph:    g,
		Projects: projects,
		Task:     "build",
		Limit:    1,
		Cache:    cache,
		Keys:     map[string]string{"api": "KEY1"},
	})

	assert.Zero(t, runner.calls, "runner should not run on a cache hit")
	require.Len(t, results, 1)
	assert.True(t, results[0].Cached, "result should be a cache hit")
	assert.Equal(t, "cached output", results[0].Result.Output, "cached output should be replayed")
}

func TestCacheHitReplaysOutputToStream(t *testing.T) {
	g, projects := singleProject(t)
	cache := &fakeCache{
		entries: map[string]task.Result{"KEY1": {ExitCode: 0, Output: "cached output\n"}},
		puts:    map[string]task.Result{},
	}
	var streamed bytes.Buffer

	task.Run(context.Background(), task.RunRequest{
		Runner:   &countingRunner{},
		Graph:    g,
		Projects: projects,
		Task:     "build",
		Limit:    1,
		Cache:    cache,
		Keys:     map[string]string{"api": "KEY1"},
		Stream:   func(project.Project) io.Writer { return &streamed },
	})

	assert.Equal(t, "cached output\n", streamed.String(), "a cache hit should replay the cached output to the stream")
}

// flushingWriter withholds every write until Flush, so a test can prove the
// replay flushes rather than leaving output stranded in a buffered writer.
type flushingWriter struct {
	pending []byte
	flushed []byte
}

func (w *flushingWriter) Write(p []byte) (int, error) {
	w.pending = append(w.pending, p...)
	return len(p), nil
}

func (w *flushingWriter) Flush() error {
	w.flushed = append(w.flushed, w.pending...)
	w.pending = nil
	return nil
}

func TestCacheHitReplayFlushesStream(t *testing.T) {
	g, projects := singleProject(t)
	cache := &fakeCache{
		entries: map[string]task.Result{"KEY1": {ExitCode: 0, Output: "no trailing newline"}},
		puts:    map[string]task.Result{},
	}
	writer := &flushingWriter{}

	task.Run(context.Background(), task.RunRequest{
		Runner:   &countingRunner{},
		Graph:    g,
		Projects: projects,
		Task:     "build",
		Limit:    1,
		Cache:    cache,
		Keys:     map[string]string{"api": "KEY1"},
		Stream:   func(project.Project) io.Writer { return writer },
	})

	assert.Equal(t, "no trailing newline", string(writer.flushed), "a cache-hit replay should flush the stream so output without a trailing newline still emits")
}

func TestAlwaysRunTaskRunsDespiteACacheHit(t *testing.T) {
	runner := &countingRunner{}
	projects := []project.Project{{Name: "api", Root: "api", Language: project.Go, AlwaysRun: []string{"build"}}}
	g, err := graph.Build(projects)
	require.NoError(t, err)
	cache := &fakeCache{
		entries: map[string]task.Result{"KEY1": {ExitCode: 0, Output: "cached output"}},
		puts:    map[string]task.Result{},
	}

	results := task.Run(context.Background(), task.RunRequest{
		Runner:   runner,
		Graph:    g,
		Projects: projects,
		Task:     "build",
		Limit:    1,
		Cache:    cache,
		Keys:     map[string]string{"api": "KEY1"},
	})

	assert.Equal(t, 1, runner.calls, "an always-run task should execute even when its key is a cache hit")
	require.Len(t, results, 1)
	assert.False(t, results[0].Cached, "an always-run task's result must not be marked cached")
}

func TestAlwaysRunTaskResultIsNotStored(t *testing.T) {
	runner := &countingRunner{}
	projects := []project.Project{{Name: "api", Root: "api", Language: project.Go, AlwaysRun: []string{"build"}}}
	g, err := graph.Build(projects)
	require.NoError(t, err)
	cache := &fakeCache{entries: map[string]task.Result{}, puts: map[string]task.Result{}}

	task.Run(context.Background(), task.RunRequest{
		Runner:   runner,
		Graph:    g,
		Projects: projects,
		Task:     "build",
		Limit:    1,
		Cache:    cache,
		Keys:     map[string]string{"api": "KEY1"},
	})

	assert.Equal(t, 1, runner.calls, "an always-run task should execute")
	assert.Empty(t, cache.puts, "an always-run task's result must not be written to the cache")
}

func TestTaskNotListedInAlwaysRunStillUsesTheCache(t *testing.T) {
	runner := &countingRunner{}
	projects := []project.Project{{Name: "api", Root: "api", Language: project.Go, AlwaysRun: []string{"deploy"}}}
	g, err := graph.Build(projects)
	require.NoError(t, err)
	cache := &fakeCache{
		entries: map[string]task.Result{"KEY1": {ExitCode: 0, Output: "cached output"}},
		puts:    map[string]task.Result{},
	}

	results := task.Run(context.Background(), task.RunRequest{
		Runner:   runner,
		Graph:    g,
		Projects: projects,
		Task:     "build",
		Limit:    1,
		Cache:    cache,
		Keys:     map[string]string{"api": "KEY1"},
	})

	assert.Zero(t, runner.calls, "a task absent from always_run should still replay from cache")
	require.Len(t, results, 1)
	assert.True(t, results[0].Cached, "a task absent from always_run should be a cache hit")
}

func TestCacheMissRunsAndStores(t *testing.T) {
	g, projects := singleProject(t)
	runner := &countingRunner{}
	cache := &fakeCache{entries: map[string]task.Result{}, puts: map[string]task.Result{}}

	results := task.Run(context.Background(), task.RunRequest{
		Runner:   runner,
		Graph:    g,
		Projects: projects,
		Task:     "build",
		Limit:    1,
		Cache:    cache,
		Keys:     map[string]string{"api": "KEY1"},
	})

	assert.Equal(t, 1, runner.calls, "runner should run once on a cache miss")
	assert.Contains(t, cache.puts, "KEY1", "result was not stored after a cache miss")
	assert.False(t, results[0].Cached, "a cache miss must not be marked cached")
}
