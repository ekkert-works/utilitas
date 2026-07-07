package graph_test

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// buildAllowingCycles discovers the workspace and builds a graph that tolerates
// cycles, failing the test on any error.
func buildAllowingCycles(t *testing.T, fsys fstest.MapFS) *graph.Graph {
	t.Helper()
	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	g, err := graph.BuildAllowingCycles(projects)
	if err != nil {
		t.Fatalf("BuildAllowingCycles: %v", err)
	}
	return g
}

func TestDetectCyclesReturnsNoneForAcyclicGraph(t *testing.T) {
	fsys := fstest.MapFS{
		"a/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/b\n")},
		"b/go.mod":        &fstest.MapFile{Data: []byte("module example.com/b\n")},
	}
	g := buildAllowingCycles(t, fsys)

	if got := g.DetectCycles(); len(got) != 0 {
		t.Errorf("DetectCycles() = %#v, want none", got)
	}
}

func TestDetectCyclesReportsTwoNodeCycle(t *testing.T) {
	fsys := fstest.MapFS{
		"a/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/b\n")},
		"b/go.mod":        &fstest.MapFile{Data: []byte("module example.com/b\n")},
		"b/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/a\n")},
	}
	g := buildAllowingCycles(t, fsys)

	got := g.DetectCycles()
	want := [][]string{{"example.com/a", "example.com/b", "example.com/a"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DetectCycles() = %#v, want %#v", got, want)
	}
}

func TestDetectCyclesReportsLongerCycleFromSmallestNode(t *testing.T) {
	// a -> c -> b -> a: the representative follows the edges out of the smallest
	// node, so the path order is a, c, b rather than the alphabetical a, b, c.
	fsys := fstest.MapFS{
		"a/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/c\n")},
		"b/go.mod":        &fstest.MapFile{Data: []byte("module example.com/b\n")},
		"b/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/a\n")},
		"c/go.mod":        &fstest.MapFile{Data: []byte("module example.com/c\n")},
		"c/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/b\n")},
	}
	g := buildAllowingCycles(t, fsys)

	got := g.DetectCycles()
	want := [][]string{{"example.com/a", "example.com/c", "example.com/b", "example.com/a"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DetectCycles() = %#v, want %#v", got, want)
	}
}

func TestDetectCyclesReportsIndependentCyclesSorted(t *testing.T) {
	// The x-y cycle is discovered first (its directories sort earlier), so a
	// sorted result proves the ordering does not depend on discovery order.
	fsys := fstest.MapFS{
		"1/go.mod":        &fstest.MapFile{Data: []byte("module example.com/x\n")},
		"1/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/y\n")},
		"2/go.mod":        &fstest.MapFile{Data: []byte("module example.com/y\n")},
		"2/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/x\n")},
		"3/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"3/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/b\n")},
		"4/go.mod":        &fstest.MapFile{Data: []byte("module example.com/b\n")},
		"4/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/a\n")},
	}
	g := buildAllowingCycles(t, fsys)

	got := g.DetectCycles()
	want := [][]string{
		{"example.com/a", "example.com/b", "example.com/a"},
		{"example.com/x", "example.com/y", "example.com/x"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DetectCycles() = %#v, want %#v", got, want)
	}
}

func TestDetectCyclesCollapsesTangleIntoOneCycle(t *testing.T) {
	// A complete triangle: every node depends on the other two. It holds many
	// elementary cycles but forms one strongly-connected tangle, so it is
	// reported as a single representative cycle.
	fsys := fstest.MapFS{
		"a/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/b\n  - example.com/c\n")},
		"b/go.mod":        &fstest.MapFile{Data: []byte("module example.com/b\n")},
		"b/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/a\n  - example.com/c\n")},
		"c/go.mod":        &fstest.MapFile{Data: []byte("module example.com/c\n")},
		"c/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/a\n  - example.com/b\n")},
	}
	g := buildAllowingCycles(t, fsys)

	got := g.DetectCycles()
	if len(got) != 1 {
		t.Fatalf("DetectCycles() = %#v, want a single cycle for one tangle", got)
	}
}

func TestBuildAllowingCyclesRejectsUnknownDependsOn(t *testing.T) {
	fsys := fstest.MapFS{
		"a/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - typo-service\n")},
	}
	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	_, err = graph.BuildAllowingCycles(projects)
	if err == nil {
		t.Fatal("BuildAllowingCycles() = nil error, want an error for unknown depends_on")
	}
	if !strings.Contains(err.Error(), "typo-service") {
		t.Errorf("error %q should name the unknown dependency", err)
	}
}

func TestDetectCyclesReportsSelfDependency(t *testing.T) {
	fsys := fstest.MapFS{
		"a/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/a\n")},
	}
	g := buildAllowingCycles(t, fsys)

	got := g.DetectCycles()
	want := [][]string{{"example.com/a", "example.com/a"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DetectCycles() = %#v, want %#v", got, want)
	}
}
