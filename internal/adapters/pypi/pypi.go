// Package pypi is the outbound adapter that publishes a Python project to the
// PyPI registry by building a distribution and uploading it with twine.
package pypi

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ekkert/utilitas/internal/project"
)

// Publisher publishes Python projects to the PyPI registry. It satisfies the
// publish.Publisher port.
type Publisher struct{}

// Publish builds a distribution into a throwaway directory and uploads it with
// twine, both run in the project's directory. Building into a fresh directory
// keeps stale artifacts from an earlier build out of the upload. Authentication
// comes from twine's own configuration (~/.pypirc, TWINE_*). A non-zero exit is
// returned as an error carrying the tool's output.
func (Publisher) Publish(p project.Project, version string) error {
	dist, err := os.MkdirTemp("", "utilitas-pypi-")
	if err != nil {
		return fmt.Errorf("pypi publish %s@%s: %w", p.Name, version, err)
	}
	defer os.RemoveAll(dist)

	if err := run(p.Root, "python", "-m", "build", "--outdir", dist); err != nil {
		return fmt.Errorf("build %s@%s: %w", p.Name, version, err)
	}

	artifacts, err := filepath.Glob(filepath.Join(dist, "*"))
	if err != nil {
		return fmt.Errorf("pypi publish %s@%s: %w", p.Name, version, err)
	}
	if len(artifacts) == 0 {
		return fmt.Errorf("pypi publish %s@%s: build produced no artifacts", p.Name, version)
	}

	if err := run(p.Root, "twine", append([]string{"upload"}, artifacts...)...); err != nil {
		return fmt.Errorf("twine upload %s@%s: %w", p.Name, version, err)
	}
	return nil
}

// run executes a command in dir, returning an error that carries the combined
// output when it exits non-zero.
func run(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
