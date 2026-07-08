package usecases_test

import (
	"slices"
	"testing"

	"github.com/ekkert/utilitas/internal/usecases"
)

// TestBuildGraphReturnsProjectsAndEdges checks that the graph over the
// db <- api <- web chain carries every project as a node and each in-repo
// dependency as an edge.
func TestBuildGraphReturnsProjectsAndEdges(t *testing.T) {
	g, err := usecases.BuildGraph(affectedWorkspace(), true)
	if err != nil {
		t.Fatalf("BuildGraph: %v", err)
	}

	for _, want := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		if !slices.Contains(g.Nodes(), want) {
			t.Errorf("nodes = %v, want %q", g.Nodes(), want)
		}
	}
	if deps := g.Dependencies("example.com/api"); !slices.Contains(deps, "example.com/db") {
		t.Errorf("api dependencies = %v, want example.com/db", deps)
	}
	if deps := g.Dependencies("example.com/web"); !slices.Contains(deps, "example.com/api") {
		t.Errorf("web dependencies = %v, want example.com/api", deps)
	}
}
