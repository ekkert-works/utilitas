package version_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/version"
)

func TestSetVersionUpdatesExistingVersion(t *testing.T) {
	existing := "name: example.com/api\nversion: 1.0.0\n"

	got, err := version.SetVersion(existing, "1.1.0")
	require.NoError(t, err)

	assert.Contains(t, got, "version: 1.1.0", "version should be updated to 1.1.0")
	assert.NotContains(t, got, "1.0.0", "old version 1.0.0 should be gone")
}

func TestSetVersionPreservesCommentsAndOtherKeys(t *testing.T) {
	existing := "name: example.com/api # the module path\n" +
		"version: 1.0.0\n" +
		"tasks:\n" +
		"  build: go build ./...\n" +
		"  test: go test ./...\n"

	got, err := version.SetVersion(existing, "2.0.0")
	require.NoError(t, err)

	for _, want := range []string{
		"version: 2.0.0",
		"# the module path",
		"name: example.com/api",
		"build: go build ./...",
		"test: go test ./...",
	} {
		assert.Containsf(t, got, want, "output dropped %q", want)
	}

	assert.Less(t, strings.Index(got, "name:"), strings.Index(got, "version:"), "name should come before version")
	assert.Less(t, strings.Index(got, "version:"), strings.Index(got, "tasks:"), "version should come before tasks")
}

func TestSetVersionInsertsVersionWhenAbsent(t *testing.T) {
	existing := "name: example.com/api\ntasks:\n  build: go build ./...\n"

	got, err := version.SetVersion(existing, "1.0.0")
	require.NoError(t, err)

	assert.Contains(t, got, "version: 1.0.0", "version field should be inserted")
	assert.Contains(t, got, "name: example.com/api", "existing name key should be preserved")
	assert.Contains(t, got, "build: go build ./...", "existing tasks should be preserved")
}

func TestSetVersionErrorsOnMalformedYAML(t *testing.T) {
	_, err := version.SetVersion("version: [1, 2", "1.0.0")
	require.Error(t, err, "malformed YAML should error")
}
