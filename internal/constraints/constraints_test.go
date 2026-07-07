package constraints_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/constraints"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

func mustBuild(t *testing.T, projects []project.Project) *graph.Graph {
	t.Helper()
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("graph.Build() = %v, want success", err)
	}
	return g
}

func TestCheckReturnsNoViolationsWithoutRules(t *testing.T) {
	projects := []project.Project{
		{Name: "web", Root: "apps/web", DependsOn: []string{"auth"}},
		{Name: "auth", Root: "libs/auth"},
	}
	g := mustBuild(t, projects)

	if violations := constraints.Check(projects, g, nil); len(violations) != 0 {
		t.Errorf("Check with no rules = %v, want no violations", violations)
	}
}
