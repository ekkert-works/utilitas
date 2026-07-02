package version_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

func TestChangelogRendersFeatureCommit(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
	}
	entries := []version.PlanEntry{
		{Project: projects[0], Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
	}
	commits := []version.Commit{
		{Subject: "feat: add health endpoint", Files: []string{"api/main.go"}},
	}

	logs := version.Changelog(projects, entries, commits)

	if len(logs) != 1 {
		t.Fatalf("Changelog returned %d changelogs, want 1", len(logs))
	}
	if logs[0].Project.Name != "api" {
		t.Errorf("changelog project = %q, want api", logs[0].Project.Name)
	}
	want := "## 1.1.0\n\n### Features\n- add health endpoint\n"
	if logs[0].Section != want {
		t.Errorf("section =\n%q\nwant\n%q", logs[0].Section, want)
	}
}
