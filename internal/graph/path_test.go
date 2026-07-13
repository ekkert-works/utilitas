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
