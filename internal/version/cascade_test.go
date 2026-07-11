package version_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

func chainGraph(t *testing.T) *graph.Graph {
	t.Helper()
	// web depends on api, api depends on db.
	projects := []project.Project{
		{Name: "web", Language: project.Go, DependsOn: []string{"api"}},
		{Name: "api", Language: project.Go, DependsOn: []string{"db"}},
		{Name: "db", Language: project.Go},
	}
	g, err := graph.Build(projects)
	require.NoError(t, err)
	return g
}

func TestCascadeMirrorsUpstreamBumpThroughChain(t *testing.T) {
	g := chainGraph(t)
	direct := map[string]version.Bump{
		"db":  version.Major,
		"api": version.None,
		"web": version.None,
	}

	effective := version.CascadeBumps(g, direct)

	for _, name := range []string{"db", "api", "web"} {
		assert.Equalf(t, version.Major, effective[name], "effective[%q] should mirror Major from db", name)
	}
}

func TestCascadeTakesMaxOfOwnAndUpstream(t *testing.T) {
	g := chainGraph(t)
	direct := map[string]version.Bump{
		"db":  version.Patch,
		"api": version.Minor,
		"web": version.None,
	}

	effective := version.CascadeBumps(g, direct)

	assert.Equal(t, version.Minor, effective["api"], "own minor beats upstream patch")
	assert.Equal(t, version.Minor, effective["web"], "web mirrors Minor from api")
}
