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

	require.NoError(t, (npm.Publisher{}).Publish(proj, "1.2.3"))

	ran, err := os.ReadFile(filepath.Join(root, "npm-ran"))
	require.NoError(t, err, "npm was not run in the project directory")
	assert.Equal(t, "publish", strings.TrimSpace(string(ran)), "npm args")
}

func TestPublishErrorsWhenNpmExitsNonZero(t *testing.T) {
	fakeNpm(t, 1)
	proj := project.Project{Name: "@org/web", Root: t.TempDir()}

	require.Error(t, (npm.Publisher{}).Publish(proj, "1.2.3"), "npm publish exiting non-zero should error")
}
