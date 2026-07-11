package version_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.NoError(t, err)
	commits := []version.Commit{
		{Subject: "feat: new api endpoint", Files: []string{"api/handler.go"}},
	}

	entries, err := version.Plan(projects, g, commits)
	require.NoError(t, err)

	byName := make(map[string]version.PlanEntry, len(entries))
	for _, e := range entries {
		byName[e.Project.Name] = e
	}

	api := byName["api"]
	assert.Equal(t, "1.0.0", api.Current, "api current version")
	assert.Equal(t, "1.1.0", api.Next, "api next version")

	web := byName["web"]
	assert.Equal(t, "2.0.0", web.Current, "web current version")
	assert.Equal(t, "2.1.0", web.Next, "web next version (cascaded minor)")
}

func TestPlanMajorBumpFromBreakingChangeFooter(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Version: "1.0.0", Root: "api", Language: project.Go},
	}
	g, err := graph.Build(projects)
	require.NoError(t, err)
	commits := []version.Commit{
		{
			Subject: "feat: paginate lists",
			Body:    "BREAKING CHANGE: list endpoints now require a cursor.",
			Files:   []string{"api/handler.go"},
		},
	}

	entries, err := version.Plan(projects, g, commits)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "2.0.0", entries[0].Next, "api bumped to 2.0.0 (major from footer)")
}

func TestPlanOmitsUnaffectedProjects(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Version: "1.0.0", Root: "api", Language: project.Go},
		{Name: "lib", Version: "1.0.0", Root: "lib", Language: project.Go},
	}
	g, err := graph.Build(projects)
	require.NoError(t, err)
	commits := []version.Commit{
		{Subject: "fix: api bug", Files: []string{"api/main.go"}},
	}

	entries, err := version.Plan(projects, g, commits)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "api", entries[0].Project.Name, "only api should be planned")
}
