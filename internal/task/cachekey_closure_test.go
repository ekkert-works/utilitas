package task_test

import (
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

// keyingOverClosureMatchesFullGraph asserts that computing cache keys over only a
// dependency-closed subset yields the same key for a target project as computing
// over the whole graph. This is the invariant that lets a run hash only the
// affected transitive closure instead of every project.
func keyingOverClosureMatchesFullGraph(t *testing.T, fsys fstest.MapFS, changed string) {
	t.Helper()

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	full, err := task.CacheKeys(fsys, g, projects, "build")
	if err != nil {
		t.Fatalf("CacheKeys (full): %v", err)
	}

	closure := selectByName(projects, g.DependencyClosure([]string{changed}))
	partial, err := task.CacheKeys(fsys, g, closure, "build")
	if err != nil {
		t.Fatalf("CacheKeys (closure): %v", err)
	}

	if partial[changed] == "" {
		t.Fatalf("closure did not produce a key for %q", changed)
	}
	if partial[changed] != full[changed] {
		t.Errorf("key for %q over closure = %q, want %q (full graph)", changed, partial[changed], full[changed])
	}
}

func selectByName(projects []project.Project, names []string) []project.Project {
	want := make(map[string]bool, len(names))
	for _, name := range names {
		want[name] = true
	}
	var selected []project.Project
	for _, p := range projects {
		if want[p.Name] {
			selected = append(selected, p)
		}
	}
	return selected
}

func TestKeyingOverClosureMatchesFullGraphDiamond(t *testing.T) {
	// a → b, a → c, b → d, c → d.
	fsys := fstest.MapFS{
		"d/go.mod":  &fstest.MapFile{Data: []byte("module example.com/d\n")},
		"d/main.go": &fstest.MapFile{Data: []byte("package d\n")},
		"b/go.mod":  &fstest.MapFile{Data: []byte("module example.com/b\n\nrequire example.com/d v0.0.0\n")},
		"b/main.go": &fstest.MapFile{Data: []byte("package b\n")},
		"c/go.mod":  &fstest.MapFile{Data: []byte("module example.com/c\n\nrequire example.com/d v0.0.0\n")},
		"c/main.go": &fstest.MapFile{Data: []byte("package c\n")},
		"a/go.mod":  &fstest.MapFile{Data: []byte("module example.com/a\n\nrequire example.com/b v0.0.0\nrequire example.com/c v0.0.0\n")},
		"a/main.go": &fstest.MapFile{Data: []byte("package a\n")},
	}

	keyingOverClosureMatchesFullGraph(t, fsys, "example.com/a")
	keyingOverClosureMatchesFullGraph(t, fsys, "example.com/b")
}

func TestKeyingOverClosureMatchesFullGraphDeepChain(t *testing.T) {
	// a → b → c → d.
	fsys := fstest.MapFS{
		"d/go.mod":  &fstest.MapFile{Data: []byte("module example.com/d\n")},
		"d/main.go": &fstest.MapFile{Data: []byte("package d\n")},
		"c/go.mod":  &fstest.MapFile{Data: []byte("module example.com/c\n\nrequire example.com/d v0.0.0\n")},
		"c/main.go": &fstest.MapFile{Data: []byte("package c\n")},
		"b/go.mod":  &fstest.MapFile{Data: []byte("module example.com/b\n\nrequire example.com/c v0.0.0\n")},
		"b/main.go": &fstest.MapFile{Data: []byte("package b\n")},
		"a/go.mod":  &fstest.MapFile{Data: []byte("module example.com/a\n\nrequire example.com/b v0.0.0\n")},
		"a/main.go": &fstest.MapFile{Data: []byte("package a\n")},
	}

	keyingOverClosureMatchesFullGraph(t, fsys, "example.com/a")
	keyingOverClosureMatchesFullGraph(t, fsys, "example.com/c")
}
