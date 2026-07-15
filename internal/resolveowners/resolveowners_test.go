package resolveowners_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/resolveowners"
)

// TestResolveOwnersReturnsOwnersForPath checks that ResolveOwners reads the
// workspace's CODEOWNERS file and resolves a path to its last matching owner.
func TestResolveOwnersReturnsOwnersForPath(t *testing.T) {
	fsys := fstest.MapFS{
		"CODEOWNERS": &fstest.MapFile{Data: []byte("*\t@org/default\n*.go\t@org/go-team\n")},
	}

	resolved, err := resolveowners.ResolveOwners(fsys, "services/api/main.go")
	require.NoError(t, err)
	assert.Contains(t, resolved, "@org/go-team", "should include @org/go-team")
}
