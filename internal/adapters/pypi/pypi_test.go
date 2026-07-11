package pypi_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/adapters/pypi"
	"github.com/ekkert/utilitas/internal/project"
)

// fakeTools installs fake `python` and `twine` executables on PATH. The fake
// python writes a distribution artifact into the --outdir it is given; both tools
// record their arguments into a file in their working directory and exit with code.
func fakeTools(t *testing.T, code int) {
	t.Helper()
	binDir := t.TempDir()

	// python args are: -m build --outdir <dir>, so $4 is the output directory.
	python := "#!/bin/sh\necho \"$@\" > python-ran\ntouch \"$4/pkg.whl\"\nexit " + strconv.Itoa(code) + "\n"
	twine := "#!/bin/sh\necho \"$@\" > twine-ran\nexit " + strconv.Itoa(code) + "\n"

	writeExecutable(t, filepath.Join(binDir, "python"), python)
	writeExecutable(t, filepath.Join(binDir, "twine"), twine)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func writeExecutable(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte(content), 0o755))
}

func readRan(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err, "expected the tool to run in the project directory")
	return strings.TrimSpace(string(data))
}

func TestPublishBuildsAndUploadsInProjectDir(t *testing.T) {
	fakeTools(t, 0)
	root := t.TempDir()
	proj := project.Project{Name: "svc", Root: root}

	require.NoError(t, (pypi.Publisher{}).Publish(proj, "1.2.3"))

	pythonRan := readRan(t, filepath.Join(root, "python-ran"))
	assert.Contains(t, pythonRan, "build", "python args should be a build invocation")

	twineRan := readRan(t, filepath.Join(root, "twine-ran"))
	assert.Contains(t, twineRan, "upload", "twine args should be an upload")
	assert.Contains(t, twineRan, "pkg.whl", "twine should upload the built artifact")
}

func TestPublishErrorsWhenAToolExitsNonZero(t *testing.T) {
	fakeTools(t, 1)
	proj := project.Project{Name: "svc", Root: t.TempDir()}

	require.Error(t, (pypi.Publisher{}).Publish(proj, "1.2.3"), "a non-zero build or upload step should error")
}
