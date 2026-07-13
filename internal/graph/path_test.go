package graph_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

func TestPathFollowsDependencyEdges(t *testing.T) {
	g := chainGraph(t)

	got := g.Path("a", "c")

	// a depends on b, which depends on c.
	want := []string{"a", "b", "c"}
	assert.Equal(t, want, got)
}

func TestPathIsNilWhenTargetIsNotADependency(t *testing.T) {
	g := chainGraph(t)

	// c depends on nothing, so there is no path from c to a.
	assert.Nil(t, g.Path("c", "a"))
}

func TestPathTakesTheShortestRoute(t *testing.T) {
	// a reaches d directly and through the longer detour a → b → c → d.
	projects := []project.Project{
		{Name: "a", Language: project.Go, DependsOn: []string{"b", "d"}},
		{Name: "b", Language: project.Go, DependsOn: []string{"c"}},
		{Name: "c", Language: project.Go, DependsOn: []string{"d"}},
		{Name: "d", Language: project.Go},
	}
	g, err := graph.Build(projects)
	require.NoError(t, err)

	got := g.Path("a", "d")

	want := []string{"a", "d"}
	assert.Equal(t, want, got)
}
