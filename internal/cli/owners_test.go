package cli_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestOwnersLogsSummary(t *testing.T) {
	var logs, out bytes.Buffer
	require.NoError(t, cli.RunOwners(infoLogger(&logs), ownersWorkspace(), "services/api/main.go", &out, false))
	assert.Contains(t, logs.String(), "resolved owners", "missing the owners summary log")
	assert.Contains(t, logs.String(), "owners=", "owners summary should carry the owners field")
}

func ownersWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"CODEOWNERS": &fstest.MapFile{Data: []byte("*\t@org/default\n*.go\t@org/go-team\n")},
	}
}

func TestOwnersTextPrintsResolvedOwners(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunOwners(nil, ownersWorkspace(), "services/api/main.go", &out, false))

	assert.Contains(t, out.String(), "@org/go-team", "output should name the go-team owner")
}

func TestOwnersResolvesFromGithubFallback(t *testing.T) {
	fsys := fstest.MapFS{
		".github/CODEOWNERS": &fstest.MapFile{Data: []byte("*\t@org/default\n*.go\t@org/go-team\n")},
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunOwners(nil, fsys, "services/api/main.go", &out, false))

	assert.Contains(t, out.String(), "@org/go-team", "owners should resolve from .github/CODEOWNERS when no root file exists")
}

func TestOwnersRootTakesPrecedenceOverGithub(t *testing.T) {
	fsys := fstest.MapFS{
		"CODEOWNERS":         &fstest.MapFile{Data: []byte("*\t@org/root-team\n")},
		".github/CODEOWNERS": &fstest.MapFile{Data: []byte("*\t@org/github-team\n")},
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunOwners(nil, fsys, "README.md", &out, false))

	assert.Contains(t, out.String(), "@org/root-team", "root CODEOWNERS should win when both exist")
	assert.NotContains(t, out.String(), "@org/github-team", ".github/CODEOWNERS should not be used when a root file exists")
}

func TestOwnersJSONEmitsOwners(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunOwners(nil, ownersWorkspace(), "README.md", &out, true))

	var got struct {
		Path   string   `json:"path"`
		Owners []string `json:"owners"`
	}
	require.NoErrorf(t, json.Unmarshal(out.Bytes(), &got), "output is not valid JSON\n%s", out.String())
	assert.Equal(t, "README.md", got.Path)
	assert.Equal(t, []string{"@org/default"}, got.Owners, "README.md should be owned by @org/default")
}
