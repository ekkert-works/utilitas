package task_test

import (
	"context"
	"testing"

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
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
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

	if runner.calls != 0 {
		t.Errorf("runner was called %d times on a cache hit, want 0", runner.calls)
	}
	if len(results) != 1 || !results[0].Cached || results[0].Result.Output != "cached output" {
		t.Errorf("result = %+v, want a cached replay of %q", results[0], "cached output")
	}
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

	if runner.calls != 1 {
		t.Errorf("runner was called %d times on a cache miss, want 1", runner.calls)
	}
	if _, ok := cache.puts["KEY1"]; !ok {
		t.Error("result was not stored after a cache miss")
	}
	if results[0].Cached {
		t.Error("a cache miss must not be marked cached")
	}
}
