package task_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

type slowRunner struct{}

func (slowRunner) Run(_ context.Context, _, _ string) (task.Result, error) {
	time.Sleep(2 * time.Millisecond)
	return task.Result{ExitCode: 0}, nil
}

func TestRunSignalsStartOnlyForExecutedTasks(t *testing.T) {
	projects := []project.Project{
		{Name: "cached", Root: "cached", Language: project.Go},
		{Name: "fresh", Root: "fresh", Language: project.Go},
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	cache := &fakeCache{
		entries: map[string]task.Result{"K-cached": {ExitCode: 0}},
		puts:    map[string]task.Result{},
	}

	var mu sync.Mutex
	var started []string

	task.Run(context.Background(), task.RunRequest{
		Runner:   &countingRunner{},
		Graph:    g,
		Projects: projects,
		Task:     "build",
		Limit:    2,
		Cache:    cache,
		Keys:     map[string]string{"cached": "K-cached", "fresh": "K-fresh"},
		Start: func(p project.Project) {
			mu.Lock()
			started = append(started, p.Name)
			mu.Unlock()
		},
	})

	// "cached" is a cache hit, so only "fresh" actually executes.
	if len(started) != 1 || started[0] != "fresh" {
		t.Fatalf("started = %v, want [fresh]", started)
	}
}

func TestRunReportsEachProjectWithItsDuration(t *testing.T) {
	projects := []project.Project{
		{Name: "a", Root: "a", Language: project.Go},
		{Name: "b", Root: "b", Language: project.Go},
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	var mu sync.Mutex
	reported := map[string]task.ProjectResult{}

	task.Run(context.Background(), task.RunRequest{
		Runner:   slowRunner{},
		Graph:    g,
		Projects: projects,
		Task:     "build",
		Limit:    2,
		Report: func(r task.ProjectResult) {
			mu.Lock()
			reported[r.Project.Name] = r
			mu.Unlock()
		},
	})

	if len(reported) != len(projects) {
		t.Fatalf("Report called for %d projects, want %d", len(reported), len(projects))
	}
	for name, r := range reported {
		if r.Duration <= 0 {
			t.Errorf("project %q reported duration %v, want > 0", name, r.Duration)
		}
	}
}
