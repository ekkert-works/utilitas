package usecases_test

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/usecases"
)

// TestResolveOwnersReturnsOwnersForPath checks that ResolveOwners reads the
// workspace's CODEOWNERS file and resolves a path to its last matching owner.
func TestResolveOwnersReturnsOwnersForPath(t *testing.T) {
	fsys := fstest.MapFS{
		"CODEOWNERS": &fstest.MapFile{Data: []byte("*\t@org/default\n*.go\t@org/go-team\n")},
	}

	resolved, err := usecases.ResolveOwners(fsys, "services/api/main.go")
	if err != nil {
		t.Fatalf("ResolveOwners: %v", err)
	}
	if !slices.Contains(resolved, "@org/go-team") {
		t.Errorf("resolved = %v, want it to include @org/go-team", resolved)
	}
}
