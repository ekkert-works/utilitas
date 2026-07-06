package npm_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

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
	if err := os.WriteFile(filepath.Join(binDir, "npm"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestPublishRunsNpmPublishInProjectDir(t *testing.T) {
	fakeNpm(t, 0)
	root := t.TempDir()
	proj := project.Project{Name: "@org/web", Root: root}

	if err := (npm.Publisher{}).Publish(proj, "1.2.3"); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	ran, err := os.ReadFile(filepath.Join(root, "npm-ran"))
	if err != nil {
		t.Fatalf("npm was not run in the project directory: %v", err)
	}
	if strings.TrimSpace(string(ran)) != "publish" {
		t.Errorf("npm args = %q, want \"publish\"", strings.TrimSpace(string(ran)))
	}
}

func TestPublishErrorsWhenNpmExitsNonZero(t *testing.T) {
	fakeNpm(t, 1)
	proj := project.Project{Name: "@org/web", Root: t.TempDir()}

	if err := (npm.Publisher{}).Publish(proj, "1.2.3"); err == nil {
		t.Fatal("expected an error when npm publish exits non-zero")
	}
}
