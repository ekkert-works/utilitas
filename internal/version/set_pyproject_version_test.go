package version_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/version"
)

func TestSetPyprojectVersionUpdatesProjectVersion(t *testing.T) {
	existing := `[build-system]
requires = ["hatchling"]

[project]
name = "svc"
# the version we ship
version = "1.0.0"
dependencies = ["requests>=2"]
`
	want := strings.Replace(existing, "1.0.0", "1.1.0", 1)

	got, err := version.SetPyprojectVersion(existing, "1.1.0")
	require.NoError(t, err)
	assert.Equal(t, want, got, "should preserve everything but the version value")
}

func TestSetPyprojectVersionLeavesOtherTableVersionUntouched(t *testing.T) {
	existing := `[tool.poetry]
version = "0.0.1"

[project]
name = "svc"
version = "1.0.0"
`
	got, err := version.SetPyprojectVersion(existing, "1.1.0")
	require.NoError(t, err)

	assert.Contains(t, got, `version = "0.0.1"`, "the [tool.poetry] version should be untouched")
	assert.Contains(t, got, `version = "1.1.0"`, "the [project] version should be updated to 1.1.0")
}

func TestSetPyprojectVersionErrorsWhenNoProjectVersion(t *testing.T) {
	existing := `[project]
name = "svc"
dynamic = ["version"]
`
	_, err := version.SetPyprojectVersion(existing, "1.1.0")
	require.Error(t, err, "pyproject.toml with no [project] version should error")
}
