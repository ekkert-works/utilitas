package version_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

func TestChangelogByRangeSectionsEachProjectFromItsOwnRange(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
		{Name: "web", Root: "web", Language: project.Go},
	}
	entries := []version.PlanEntry{
		{Project: projects[0], Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
		{Project: projects[1], Bump: version.Patch, Current: "2.0.0", Next: "2.0.1"},
	}
	// api's range includes a commit that touches web (co-changed). web's own range
	// does not, because web was released after it. That commit must appear in
	// neither section: api does not own it, and it is outside web's range.
	commitsByProject := map[string][]version.Commit{
		"api": {
			{Subject: "feat: api endpoint", Files: []string{"api/main.go"}},
			{Subject: "fix: shared web tweak", Files: []string{"web/page.go"}},
		},
		"web": {
			{Subject: "fix: web only", Files: []string{"web/other.go"}},
		},
	}

	logs := version.ChangelogByRange(projects, entries, commitsByProject)

	sections := make(map[string]string, len(logs))
	for _, log := range logs {
		sections[log.Project.Name] = log.Section
	}
	if want := "## 1.1.0\n\n### Features\n- api endpoint\n"; sections["api"] != want {
		t.Errorf("api section =\n%q\nwant\n%q", sections["api"], want)
	}
	if want := "## 2.0.1\n\n### Bug Fixes\n- web only\n"; sections["web"] != want {
		t.Errorf("web section =\n%q\nwant\n%q", sections["web"], want)
	}
}
