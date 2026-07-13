package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGraphWhyPrintsThePath(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	stdout, stderr, err := runGraphCommand(t, dir, "why", "web", "db")
	require.NoErrorf(t, err, "graph why\nstderr:\n%s", stderr)

	assert.Equal(t, "web -> api -> db\n", stdout)
}

func TestGraphWhyReportsNoPathAndReverse(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	// db does not depend on web, but web depends on db.
	stdout, stderr, err := runGraphCommand(t, dir, "why", "db", "web")
	require.NoErrorf(t, err, "graph why\nstderr:\n%s", stderr)

	assert.Contains(t, stdout, "no dependency path from db to web")
	assert.Contains(t, stdout, "web depends on db", "output should note the reverse relationship")
}

func TestGraphWhyFormatJSON(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	stdout, stderr, err := runGraphCommand(t, dir, "why", "web", "db", "--format", "json")
	require.NoErrorf(t, err, "graph why --format json\nstderr:\n%s", stderr)

	var got struct {
		From string   `json:"from"`
		To   string   `json:"to"`
		Path []string `json:"path"`
	}
	require.NoErrorf(t, json.Unmarshal([]byte(stdout), &got), "stdout is not valid JSON\n%s", stdout)
	assert.Equal(t, "web", got.From)
	assert.Equal(t, "db", got.To)
	assert.Equal(t, []string{"web", "api", "db"}, got.Path)
}
