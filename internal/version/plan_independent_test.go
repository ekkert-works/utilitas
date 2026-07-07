package version_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

func TestPlanIndependentIgnoresCommitsInRangeThatTouchAnotherProject(t *testing.T) {
	// web's range happens to include a commit that only touches api's files.
	// Since web owns none of them, it must not be bumped.
	projects := []project.Project{
		{Name: "api", Version: "1.0.0", Root: "api", Language: project.Go},
		{Name: "web", Version: "1.0.0", Root: "web", Language: project.Go},
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	apiFeat := version.Commit{Subject: "feat: new endpoint", Files: []string{"api/handler.go"}}
	commitsByProject := map[string][]version.Commit{
		"api": {apiFeat},
		"web": {apiFeat},
	}

	entries, err := version.PlanIndependent(projects, g, commitsByProject)
	if err != nil {
		t.Fatalf("PlanIndependent: %v", err)
	}

	if len(entries) != 1 || entries[0].Project.Name != "api" {
		t.Errorf("plan = %+v, want only api bumped", entries)
	}
}

func TestPlanIndependentCascadesToADependentWithAnEmptyRange(t *testing.T) {
	// web depends on api and has no commits in its own range. api's feat must
	// still cascade a minor bump to web.
	projects := []project.Project{
		{Name: "web", Version: "2.0.0", Root: "web", Language: project.Go, DependsOn: []string{"api"}},
		{Name: "api", Version: "1.0.0", Root: "api", Language: project.Go},
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	commitsByProject := map[string][]version.Commit{
		"api": {{Subject: "feat: new endpoint", Files: []string{"api/handler.go"}}},
		"web": nil,
	}

	entries, err := version.PlanIndependent(projects, g, commitsByProject)
	if err != nil {
		t.Fatalf("PlanIndependent: %v", err)
	}

	byName := make(map[string]version.PlanEntry, len(entries))
	for _, e := range entries {
		byName[e.Project.Name] = e
	}
	if e := byName["web"]; e.Next != "2.1.0" {
		t.Errorf("web next = %q, want 2.1.0 (cascaded from api)", e.Next)
	}
}

func TestPlanIndependentBumpsEachProjectFromItsOwnRange(t *testing.T) {
	// Each project carries its own commit range. api saw a feat, web a fix, so
	// they bump by different amounts from their own current versions.
	projects := []project.Project{
		{Name: "api", Version: "1.0.0", Root: "api", Language: project.Go},
		{Name: "web", Version: "1.0.0", Root: "web", Language: project.Go},
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	commitsByProject := map[string][]version.Commit{
		"api": {{Subject: "feat: new endpoint", Files: []string{"api/handler.go"}}},
		"web": {{Subject: "fix: layout", Files: []string{"web/page.go"}}},
	}

	entries, err := version.PlanIndependent(projects, g, commitsByProject)
	if err != nil {
		t.Fatalf("PlanIndependent: %v", err)
	}

	byName := make(map[string]version.PlanEntry, len(entries))
	for _, e := range entries {
		byName[e.Project.Name] = e
	}
	if e := byName["api"]; e.Next != "1.1.0" {
		t.Errorf("api next = %q, want 1.1.0 (its own feat)", e.Next)
	}
	if e := byName["web"]; e.Next != "1.0.1" {
		t.Errorf("web next = %q, want 1.0.1 (its own fix)", e.Next)
	}
}
