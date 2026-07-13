package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGraphShowPrintsFactsAndDependencies(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	stdout, stderr, err := runGraphCommand(t, dir, "show", "api")
	require.NoErrorf(t, err, "graph show\nstderr:\n%s", stderr)

	assert.Contains(t, stdout, "api", "output should name the project")
	assert.Contains(t, stdout, "go", "output should show the language")
	assert.Contains(t, stdout, "go test ./...", "output should show a resolved task command")
	assert.Contains(t, stdout, "db", "output should list the dependency")
	assert.Contains(t, stdout, "web", "output should list the dependent")
}

func TestGraphShowFormatJSON(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	stdout, stderr, err := runGraphCommand(t, dir, "show", "api", "--format", "json")
	require.NoErrorf(t, err, "graph show --format json\nstderr:\n%s", stderr)

	var got struct {
		Name         string            `json:"name"`
		Language     string            `json:"language"`
		Root         string            `json:"root"`
		Tasks        map[string]string `json:"tasks"`
		Dependencies []string          `json:"dependencies"`
		Dependents   []string          `json:"dependents"`
	}
	require.NoErrorf(t, json.Unmarshal([]byte(stdout), &got), "stdout is not valid JSON\n%s", stdout)
	assert.Equal(t, "api", got.Name)
	assert.Equal(t, "go", got.Language)
	assert.Equal(t, []string{"db"}, got.Dependencies)
	assert.Equal(t, []string{"web"}, got.Dependents)
}

func TestGraphShowErrorsOnUnknownProject(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	_, _, err := runGraphCommand(t, dir, "show", "nope")
	require.Error(t, err, "graph show on an unknown project should error")
	assert.ErrorContains(t, err, "nope", "error should name the unknown project")
}
