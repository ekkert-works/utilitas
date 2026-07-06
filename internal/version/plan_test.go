package version_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

func TestPlanComputesNextVersionsWithCascade(t *testing.T) {
	// web depends on api. A feat lands in api; web's own files are untouched.
	projects := []project.Project{
		{Name: "web", Version: "2.0.0", Root: "web", Language: project.Go, DependsOn: []string{"api"}},
		{Name: "api", Version: "1.0.0", Root: "api", Language: project.Go},
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	commits := []version.Commit{
		{Subject: "feat: new api endpoint", Files: []string{"api/handler.go"}},
	}

	entries, err := version.Plan(projects, g, commits)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	byName := make(map[string]version.PlanEntry, len(entries))
	for _, e := range entries {
		byName[e.Project.Name] = e
	}

	if e := byName["api"]; e.Current != "1.0.0" || e.Next != "1.1.0" {
		t.Errorf("api plan = %s -> %s, want 1.0.0 -> 1.1.0", e.Current, e.Next)
	}
	if e := byName["web"]; e.Current != "2.0.0" || e.Next != "2.1.0" {
		t.Errorf("web plan = %s -> %s, want 2.0.0 -> 2.1.0 (cascaded minor)", e.Current, e.Next)
	}
}

func TestPlanMajorBumpFromBreakingChangeFooter(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Version: "1.0.0", Root: "api", Language: project.Go},
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	commits := []version.Commit{
		{
			Subject: "feat: paginate lists",
			Body:    "BREAKING CHANGE: list endpoints now require a cursor.",
			Files:   []string{"api/handler.go"},
		},
	}

	entries, err := version.Plan(projects, g, commits)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(entries) != 1 || entries[0].Next != "2.0.0" {
		t.Errorf("plan = %+v, want api bumped to 2.0.0 (major from footer)", entries)
	}
}

func TestPlanOmitsUnaffectedProjects(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Version: "1.0.0", Root: "api", Language: project.Go},
		{Name: "lib", Version: "1.0.0", Root: "lib", Language: project.Go},
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	commits := []version.Commit{
		{Subject: "fix: api bug", Files: []string{"api/main.go"}},
	}

	entries, err := version.Plan(projects, g, commits)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(entries) != 1 || entries[0].Project.Name != "api" {
		t.Errorf("plan = %+v, want only api", entries)
	}
}
