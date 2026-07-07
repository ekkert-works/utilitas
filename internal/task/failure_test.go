package task_test

import (
	"context"
	"sync"
	"testing"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

type failingRunner struct {
	mu          sync.Mutex
	failWorkdir string
	ran         map[string]bool
}

func (r *failingRunner) Run(_ context.Context, workdir, _ string) (task.Result, error) {
	r.mu.Lock()
	r.ran[workdir] = true
	r.mu.Unlock()

	if workdir == r.failWorkdir {
		return task.Result{ExitCode: 1, Output: "boom"}, nil
	}
	return task.Result{ExitCode: 0}, nil
}

func indexResults(results []task.ProjectResult) map[string]task.ProjectResult {
	byName := make(map[string]task.ProjectResult, len(results))
	for _, r := range results {
		byName[r.Project.Name] = r
	}
	return byName
}

func TestFailedTaskSkipsDependents(t *testing.T) {
	// web depends on api; api's task fails.
	projects := []project.Project{
		{Name: "web", Root: "web", Language: project.Go, DependsOn: []string{"api"}},
		{Name: "api", Root: "api", Language: project.Go},
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	runner := &failingRunner{failWorkdir: "api", ran: map[string]bool{}}
	results := task.Run(context.Background(), task.RunRequest{Runner: runner, Graph: g, Projects: projects, Task: "build", Limit: 2})

	byName := indexResults(results)
	if byName["api"].Result.ExitCode != 1 {
		t.Errorf("api result = %+v, want a non-zero exit", byName["api"].Result)
	}
	if !byName["web"].Skipped {
		t.Error("web should be skipped because its dependency api failed")
	}

	runner.mu.Lock()
	defer runner.mu.Unlock()
	if runner.ran["web"] {
		t.Error("web's task must not run when its dependency failed")
	}
}

func TestContinueRunsDependentOfFailedDependency(t *testing.T) {
	// web depends on api; api's task fails.
	projects := []project.Project{
		{Name: "web", Root: "web", Language: project.Go, DependsOn: []string{"api"}},
		{Name: "api", Root: "api", Language: project.Go},
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	runner := &failingRunner{failWorkdir: "api", ran: map[string]bool{}}
	results := task.Run(context.Background(), task.RunRequest{Runner: runner, Graph: g, Projects: projects, Task: "build", Limit: 2, ContinueOnFailure: true})

	byName := indexResults(results)
	if byName["web"].Skipped {
		t.Error("web should run, not be skipped: ContinueOnFailure keeps going past a failed dependency")
	}

	runner.mu.Lock()
	defer runner.mu.Unlock()
	if !runner.ran["web"] {
		t.Error("web's task must run when ContinueOnFailure is set, even though its dependency failed")
	}
}

func TestContinueLiftsTheWholeSkipCascade(t *testing.T) {
	// c depends on b, b depends on a; a's task fails. Without ContinueOnFailure the
	// skip would cascade from a down through b to c.
	projects := []project.Project{
		{Name: "c", Root: "c", Language: project.Go, DependsOn: []string{"b"}},
		{Name: "b", Root: "b", Language: project.Go, DependsOn: []string{"a"}},
		{Name: "a", Root: "a", Language: project.Go},
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	runner := &failingRunner{failWorkdir: "a", ran: map[string]bool{}}
	results := task.Run(context.Background(), task.RunRequest{Runner: runner, Graph: g, Projects: projects, Task: "build", Limit: 3, ContinueOnFailure: true})

	byName := indexResults(results)
	for _, name := range []string{"b", "c"} {
		if byName[name].Skipped {
			t.Errorf("%s should run, not be skipped: ContinueOnFailure lifts the whole skip cascade", name)
		}
	}

	runner.mu.Lock()
	defer runner.mu.Unlock()
	for _, workdir := range []string{"b", "c"} {
		if !runner.ran[workdir] {
			t.Errorf("%s's task must run under ContinueOnFailure even though the chain root failed", workdir)
		}
	}
}
