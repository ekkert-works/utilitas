package task_test

import (
	"reflect"
	"testing"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

type recordingRunner struct {
	order []string
}

func (r *recordingRunner) Run(workdir, _ string) (task.Result, error) {
	r.order = append(r.order, workdir)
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
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	runner := &recordingRunner{}
	results := task.Run(runner, g, projects, "build")

	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
	want := []string{"db", "api", "web"}
	if !reflect.DeepEqual(runner.order, want) {
		t.Errorf("run order = %v, want dependency-first %v", runner.order, want)
	}
}
