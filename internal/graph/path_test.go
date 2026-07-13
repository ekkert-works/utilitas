package graph_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
