package task_test

import (
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

func keysFor(t *testing.T, fsys fstest.MapFS) map[string]string {
	t.Helper()
	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	keys, err := task.CacheKeys(fsys, g, projects, "build")
	if err != nil {
		t.Fatalf("CacheKeys: %v", err)
	}
	return keys
}

func TestCacheKeyIsDeterministicAndNonEmpty(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod":  &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/main.go": &fstest.MapFile{Data: []byte("package main\n")},
	}

	first := keysFor(t, fsys)["example.com/api"]
	second := keysFor(t, fsys)["example.com/api"]
	if first == "" {
		t.Fatal("cache key is empty")
	}
	if first != second {
		t.Errorf("cache key not deterministic: %q vs %q", first, second)
	}
}

func TestCacheKeyChangesWhenFileChanges(t *testing.T) {
	before := keysFor(t, fstest.MapFS{
		"api/go.mod":  &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/main.go": &fstest.MapFile{Data: []byte("package main\n")},
	})
	after := keysFor(t, fstest.MapFS{
		"api/go.mod":  &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/main.go": &fstest.MapFile{Data: []byte("package main // edited\n")},
	})

	if before["example.com/api"] == after["example.com/api"] {
		t.Error("cache key did not change when a source file changed")
	}
}
