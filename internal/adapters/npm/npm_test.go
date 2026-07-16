package npm_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/adapters/npm"
	"github.com/ekkert/utilitas/internal/project"
)

// fakeNpm installs a fake `npm` on PATH that records its arguments into a file in
// its own working directory, then exits with code. Recording relative to the
// working directory keeps the assertion free of temp-dir symlink resolution.
func fakeNpm(t *testing.T, code int) {
	t.Helper()
	binDir := t.TempDir()
	script := "#!/bin/sh\necho \"$@\" > npm-ran\nexit " + strconv.Itoa(code) + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(binDir, "npm"), []byte(script), 0o755))
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestPublishRunsNpmPublishInProjectDir(t *testing.T) {
	fakeNpm(t, 0)
	root := t.TempDir()
	proj := project.Project{Name: "@org/web", Root: root}

	version, err := (npm.Publisher{}).Publish(proj, "1.2.3")
	require.NoError(t, err)

	ran, err := os.ReadFile(filepath.Join(root, "npm-ran"))
	require.NoError(t, err, "npm was not run in the project directory")
	assert.Equal(t, "publish", strings.TrimSpace(string(ran)), "npm args")
	assert.Equal(t, "1.2.3", version, "npm reports the version it published")
}

func TestPublishErrorsWhenNpmExitsNonZero(t *testing.T) {
	fakeNpm(t, 1)
	proj := project.Project{Name: "@org/web", Root: t.TempDir()}

	_, err := (npm.Publisher{}).Publish(proj, "1.2.3")
	require.Error(t, err, "npm publish exiting non-zero should error")
}
