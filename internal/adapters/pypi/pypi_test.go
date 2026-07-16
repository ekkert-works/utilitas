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

// fakeTools installs fake tools that build a wheel named for version 1.2.3.
func fakeTools(t *testing.T, code int) {
	t.Helper()
	fakeToolsProducing(t, code, "svc-1.2.3-py3-none-any.whl")
}

// fakeToolsProducing installs fake `python` and `twine` executables on PATH. The
// fake python writes the named artifact into the --outdir it is given; both tools
// record their arguments into a file in their working directory and exit with code.
func fakeToolsProducing(t *testing.T, code int, artifact string) {
	t.Helper()
	binDir := t.TempDir()

	// python args are: -m build --outdir <dir>, so $4 is the output directory.
	python := "#!/bin/sh\necho \"$@\" > python-ran\ntouch \"$4/" + artifact + "\"\nexit " + strconv.Itoa(code) + "\n"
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

	version, err := (pypi.Publisher{}).Publish(proj, "1.2.3")
	require.NoError(t, err)

	pythonRan := readRan(t, filepath.Join(root, "python-ran"))
	assert.Contains(t, pythonRan, "build", "python args should be a build invocation")

	twineRan := readRan(t, filepath.Join(root, "twine-ran"))
	assert.Contains(t, twineRan, "upload", "twine args should be an upload")
	assert.Contains(t, twineRan, "svc-1.2.3-py3-none-any.whl", "twine should upload the built artifact")
	assert.Equal(t, "1.2.3", version, "the published version is read from the built wheel")
}

func TestPublishReturnsVersionFromBuiltArtifact(t *testing.T) {
	fakeToolsProducing(t, 0, "svc-9.9.9-py3-none-any.whl")
	proj := project.Project{Name: "svc", Root: t.TempDir()}

	version, err := (pypi.Publisher{}).Publish(proj, "")
	require.NoError(t, err)
	assert.Equal(t, "9.9.9", version, "a dynamic project's version comes from the built wheel filename")
}

func TestPublishErrorsWhenAToolExitsNonZero(t *testing.T) {
	fakeTools(t, 1)
	proj := project.Project{Name: "svc", Root: t.TempDir()}

	_, err := (pypi.Publisher{}).Publish(proj, "1.2.3")
	require.Error(t, err, "a non-zero build or upload step should error")
}
