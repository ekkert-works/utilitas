package usecases_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/usecases"
)

// TestBuildGraphReturnsProjectsAndEdges checks that the graph over the
// db <- api <- web chain carries every project as a node and each in-repo
// dependency as an edge.
func TestBuildGraphReturnsProjectsAndEdges(t *testing.T) {
	g, err := usecases.BuildGraph(affectedWorkspace(), true)
	require.NoError(t, err)

	for _, want := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		assert.Containsf(t, g.Nodes(), want, "nodes should include %q", want)
	}
	assert.Contains(t, g.Dependencies("example.com/api"), "example.com/db", "api should depend on db")
	assert.Contains(t, g.Dependencies("example.com/web"), "example.com/api", "web should depend on api")
}
