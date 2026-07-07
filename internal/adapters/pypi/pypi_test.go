package pypi_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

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
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func readRan(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("expected the tool to run in the project directory: %v", err)
	}
	return strings.TrimSpace(string(data))
}

func TestPublishBuildsAndUploadsInProjectDir(t *testing.T) {
	fakeTools(t, 0)
	root := t.TempDir()
	proj := project.Project{Name: "svc", Root: root}

	if err := (pypi.Publisher{}).Publish(proj, "1.2.3"); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	if ran := readRan(t, filepath.Join(root, "python-ran")); !strings.Contains(ran, "build") {
		t.Errorf("python args = %q, want a build invocation", ran)
	}
	ran := readRan(t, filepath.Join(root, "twine-ran"))
	if !strings.Contains(ran, "upload") || !strings.Contains(ran, "pkg.whl") {
		t.Errorf("twine args = %q, want an upload of the built artifact", ran)
	}
}

func TestPublishErrorsWhenAToolExitsNonZero(t *testing.T) {
	fakeTools(t, 1)
	proj := project.Project{Name: "svc", Root: t.TempDir()}

	if err := (pypi.Publisher{}).Publish(proj, "1.2.3"); err == nil {
		t.Fatal("expected an error when a build or upload step exits non-zero")
	}
}
