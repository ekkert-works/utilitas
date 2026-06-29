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

func TestUpstreamChangeInvalidatesDownstreamKey(t *testing.T) {
	// web depends on api; only api's source changes between the two snapshots.
	before := keysFor(t, fstest.MapFS{
		"api/go.mod":  &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/main.go": &fstest.MapFile{Data: []byte("package main\n")},
		"web/go.mod":  &fstest.MapFile{Data: []byte("module example.com/web\n\nrequire example.com/api v0.0.0\n")},
		"web/main.go": &fstest.MapFile{Data: []byte("package web\n")},
	})
	after := keysFor(t, fstest.MapFS{
		"api/go.mod":  &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/main.go": &fstest.MapFile{Data: []byte("package main // edited\n")},
		"web/go.mod":  &fstest.MapFile{Data: []byte("module example.com/web\n\nrequire example.com/api v0.0.0\n")},
		"web/main.go": &fstest.MapFile{Data: []byte("package web\n")},
	})

	if before["example.com/web"] == after["example.com/web"] {
		t.Error("downstream cache key did not change when an upstream project changed")
	}
}

func TestCacheKeyIgnoresFilesUnderAGitignoredDirectory(t *testing.T) {
	// A file under a directory the project's own .gitignore excludes must not
	// affect the cache key.
	without := keysFor(t, fstest.MapFS{
		"api/go.mod":     &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/main.go":    &fstest.MapFile{Data: []byte("package main\n")},
		"api/.gitignore": &fstest.MapFile{Data: []byte("node_modules\n")},
	})
	with := keysFor(t, fstest.MapFS{
		"api/go.mod":                     &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/main.go":                    &fstest.MapFile{Data: []byte("package main\n")},
		"api/.gitignore":                 &fstest.MapFile{Data: []byte("node_modules\n")},
		"api/node_modules/dep/index.js":  &fstest.MapFile{Data: []byte("module.exports = 1\n")},
		"api/node_modules/dep/extra.txt": &fstest.MapFile{Data: []byte("noise\n")},
	})

	if without["example.com/api"] != with["example.com/api"] {
		t.Error("cache key changed when a gitignored file was added; ignored files must not affect the key")
	}
}

func TestCacheKeyIgnoresTheGitDirectory(t *testing.T) {
	// .git is not listed in .gitignore but git ignores it implicitly; its
	// contents must not affect the cache key.
	without := keysFor(t, fstest.MapFS{
		"go.mod":  &fstest.MapFile{Data: []byte("module example.com/root\n")},
		"main.go": &fstest.MapFile{Data: []byte("package main\n")},
	})
	with := keysFor(t, fstest.MapFS{
		"go.mod":             &fstest.MapFile{Data: []byte("module example.com/root\n")},
		"main.go":            &fstest.MapFile{Data: []byte("package main\n")},
		".git/HEAD":          &fstest.MapFile{Data: []byte("ref: refs/heads/main\n")},
		".git/objects/blob1": &fstest.MapFile{Data: []byte("noise\n")},
	})

	if without["example.com/root"] != with["example.com/root"] {
		t.Error("cache key changed when .git contents were added; the .git directory must be excluded")
	}
}

func TestCacheKeyHonorsAnAncestorGitignore(t *testing.T) {
	// node_modules is ignored by the workspace-root .gitignore; a nested copy
	// under a subproject must not affect that subproject's key.
	without := keysFor(t, fstest.MapFS{
		".gitignore":  &fstest.MapFile{Data: []byte("node_modules\n")},
		"web/go.mod":  &fstest.MapFile{Data: []byte("module example.com/web\n")},
		"web/main.go": &fstest.MapFile{Data: []byte("package web\n")},
	})
	with := keysFor(t, fstest.MapFS{
		".gitignore":                    &fstest.MapFile{Data: []byte("node_modules\n")},
		"web/go.mod":                    &fstest.MapFile{Data: []byte("module example.com/web\n")},
		"web/main.go":                   &fstest.MapFile{Data: []byte("package web\n")},
		"web/node_modules/dep/index.js": &fstest.MapFile{Data: []byte("module.exports = 1\n")},
	})

	if without["example.com/web"] != with["example.com/web"] {
		t.Error("cache key changed when a file ignored by an ancestor .gitignore was added")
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
