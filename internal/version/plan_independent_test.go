package version_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.NoError(t, err)
	apiFeat := version.Commit{Subject: "feat: new endpoint", Files: []string{"api/handler.go"}}
	commitsByProject := map[string][]version.Commit{
		"api": {apiFeat},
		"web": {apiFeat},
	}

	entries, err := version.PlanIndependent(projects, g, commitsByProject)
	require.NoError(t, err)

	require.Len(t, entries, 1)
	assert.Equal(t, "api", entries[0].Project.Name, "only api should be bumped")
}

func TestPlanIndependentCascadesToADependentWithAnEmptyRange(t *testing.T) {
	// web depends on api and has no commits in its own range. api's feat must
	// still cascade a minor bump to web.
	projects := []project.Project{
		{Name: "web", Version: "2.0.0", Root: "web", Language: project.Go, DependsOn: []string{"api"}},
		{Name: "api", Version: "1.0.0", Root: "api", Language: project.Go},
	}
	g, err := graph.Build(projects)
	require.NoError(t, err)
	commitsByProject := map[string][]version.Commit{
		"api": {{Subject: "feat: new endpoint", Files: []string{"api/handler.go"}}},
		"web": nil,
	}

	entries, err := version.PlanIndependent(projects, g, commitsByProject)
	require.NoError(t, err)

	byName := make(map[string]version.PlanEntry, len(entries))
	for _, e := range entries {
		byName[e.Project.Name] = e
	}
	assert.Equal(t, "2.1.0", byName["web"].Next, "web next should cascade from api")
}

func TestPlanIndependentBumpsEachProjectFromItsOwnRange(t *testing.T) {
	// Each project carries its own commit range. api saw a feat, web a fix, so
	// they bump by different amounts from their own current versions.
	projects := []project.Project{
		{Name: "api", Version: "1.0.0", Root: "api", Language: project.Go},
		{Name: "web", Version: "1.0.0", Root: "web", Language: project.Go},
	}
	g, err := graph.Build(projects)
	require.NoError(t, err)
	commitsByProject := map[string][]version.Commit{
		"api": {{Subject: "feat: new endpoint", Files: []string{"api/handler.go"}}},
		"web": {{Subject: "fix: layout", Files: []string{"web/page.go"}}},
	}

	entries, err := version.PlanIndependent(projects, g, commitsByProject)
	require.NoError(t, err)

	byName := make(map[string]version.PlanEntry, len(entries))
	for _, e := range entries {
		byName[e.Project.Name] = e
	}
	assert.Equal(t, "1.1.0", byName["api"].Next, "api next from its own feat")
	assert.Equal(t, "1.0.1", byName["web"].Next, "web next from its own fix")
}
