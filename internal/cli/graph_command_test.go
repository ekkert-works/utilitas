package cli_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

// runGraphCommand drives the graph command end to end against a workspace on disk,
// returning its stdout, stderr, and the execution error.
func runGraphCommand(t *testing.T, dir string, args ...string) (string, string, error) {
	t.Helper()
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(append([]string{"graph", "--root", dir}, args...))
	err := cmd.Execute()
	return stdout.String(), stderr.String(), err
}

// writeChainWorkspace lays down web -> api -> db on disk with short names.
func writeChainWorkspace(t *testing.T, dir string) {
	t.Helper()
	writeRepoFile(t, dir, "web/go.mod", "module example.com/web\n\nrequire example.com/api v0.0.0\n")
	writeRepoFile(t, dir, "web/utilitas.yaml", "name: web\n")
	writeRepoFile(t, dir, "api/go.mod", "module example.com/api\n\nrequire example.com/db v0.0.0\n")
	writeRepoFile(t, dir, "api/utilitas.yaml", "name: api\n")
	writeRepoFile(t, dir, "db/go.mod", "module example.com/db\n")
	writeRepoFile(t, dir, "db/utilitas.yaml", "name: db\n")
}

func TestGraphCommandWithoutSubcommandStillEmitsDOT(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	stdout, stderr, err := runGraphCommand(t, dir)
	require.NoErrorf(t, err, "graph command\nstderr:\n%s", stderr)

	// Adding show/why as subcommands must not change the default DOT output.
	assert.Contains(t, stdout, "digraph utilitas {", "bare graph should still print DOT")
	assert.Contains(t, stdout, `"web" -> "api"`, "DOT should carry the dependency edges")
}

func TestGraphCommandFormatTreeEmitsTree(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	stdout, stderr, err := runGraphCommand(t, dir, "--format", "tree")
	require.NoErrorf(t, err, "graph command\nstderr:\n%s", stderr)

	want := "web\n└── api\n    └── db\n"
	assert.Equal(t, want, stdout)
}

func TestGraphCommandJSONFlagStillEmitsJSON(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	stdout, stderr, err := runGraphCommand(t, dir, "--json")
	require.NoErrorf(t, err, "graph command\nstderr:\n%s", stderr)

	var got struct {
		Nodes []string `json:"nodes"`
	}
	require.NoErrorf(t, json.Unmarshal([]byte(stdout), &got), "stdout is not valid JSON\n%s", stdout)
	assert.Contains(t, stderr, "deprecated", "stderr should warn that --json is deprecated")
}

func TestGraphCommandJSONAndFormatAreMutuallyExclusive(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	_, _, err := runGraphCommand(t, dir, "--json", "--format", "tree")
	require.Error(t, err, "graph --json --format=tree should return a mutual-exclusion error")
	assert.ErrorContains(t, err, "json", "error should name the conflicting flags")
	assert.ErrorContains(t, err, "format", "error should name the conflicting flags")
}
