package version_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/version"
)

func TestSetPackageJSONVersionUpdatesTopLevelVersion(t *testing.T) {
	existing := `{
  "name": "@org/web",
  "version": "1.0.0",
  "dependencies": {
    "react": "^18"
  }
}
`
	want := strings.Replace(existing, "1.0.0", "1.1.0", 1)

	got, err := version.SetPackageJSONVersion(existing, "1.1.0")
	require.NoError(t, err)
	assert.Equal(t, want, got, "should preserve everything but the version value")
}

func TestSetPackageJSONVersionLeavesNestedVersionUntouched(t *testing.T) {
	existing := `{
  "name": "@org/web",
  "scripts": {
    "version": "echo bump"
  },
  "version": "1.0.0"
}
`
	got, err := version.SetPackageJSONVersion(existing, "1.1.0")
	require.NoError(t, err)

	assert.Contains(t, got, `"version": "echo bump"`, "nested scripts.version should be untouched")
	assert.Contains(t, got, `"version": "1.1.0"`, "top-level version should be updated to 1.1.0")
	assert.NotContains(t, got, "1.0.0", "old top-level version should be gone")
}

func TestSetPackageJSONVersionErrorsWhenNoTopLevelVersion(t *testing.T) {
	existing := `{
  "name": "@org/web"
}
`
	_, err := version.SetPackageJSONVersion(existing, "1.1.0")
	require.Error(t, err, "package.json with no top-level version should error")
}
