package graph_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// diamondGraph builds a → b, a → c, b → d, c → d.
func diamondGraph(t *testing.T) *graph.Graph {
	t.Helper()
	projects := []project.Project{
		{Name: "a", Language: project.Go, DependsOn: []string{"b", "c"}},
		{Name: "b", Language: project.Go, DependsOn: []string{"d"}},
		{Name: "c", Language: project.Go, DependsOn: []string{"d"}},
		{Name: "d", Language: project.Go},
	}
	g, err := graph.Build(projects)
	require.NoError(t, err)
	return g
}

func TestDependencyClosureIncludesTransitiveDependencies(t *testing.T) {
	g := diamondGraph(t)

	got := g.DependencyClosure([]string{"a"})

	want := []string{"a", "b", "c", "d"}
	assert.Equal(t, want, got)
}

func TestDependencyClosureOfALeafIsItself(t *testing.T) {
	g := diamondGraph(t)

	got := g.DependencyClosure([]string{"d"})

	want := []string{"d"}
	assert.Equal(t, want, got)
}

func TestDependencyClosureStopsAtSharedDependency(t *testing.T) {
	g := diamondGraph(t)

	got := g.DependencyClosure([]string{"b"})

	// b pulls in d but not the unrelated a or c.
	want := []string{"b", "d"}
	assert.Equal(t, want, got)
}

// chainGraph builds a → b → c (a depends on b, b depends on c).
func chainGraph(t *testing.T) *graph.Graph {
	t.Helper()
	projects := []project.Project{
		{Name: "a", Language: project.Go, DependsOn: []string{"b"}},
		{Name: "b", Language: project.Go, DependsOn: []string{"c"}},
		{Name: "c", Language: project.Go},
	}
	g, err := graph.Build(projects)
	require.NoError(t, err)
	return g
}

func TestDependentsClosureIncludesTransitiveDependents(t *testing.T) {
	g := chainGraph(t)

	got := g.DependentsClosure([]string{"c"})

	// c is depended on by b, which is depended on by a.
	want := []string{"a", "b", "c"}
	assert.Equal(t, want, got)
}

func TestDependentsClosureDeduplicatesSharedDependents(t *testing.T) {
	g := diamondGraph(t)

	got := g.DependentsClosure([]string{"d"})

	// a reaches d through both b and c but appears once.
	want := []string{"a", "b", "c", "d"}
	assert.Equal(t, want, got)
}
