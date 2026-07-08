// Package usecases holds the framework-free features utilitas exposes. Each use
// case composes the domain packages and returns a structured result; the CLI
// adapter formats that result and emits telemetry.
package usecases

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/project"
)

// ListProjects discovers the workspace's projects. By default it keeps only the
// projects that have opted in with a utilitas.yaml, the set utilitas manages;
// includeAll returns every discovered project.
func ListProjects(fsys fs.FS, includeAll bool) ([]project.Project, error) {
	projects, err := project.Discover(fsys)
	if err != nil {
		return nil, err
	}
	if includeAll {
		return projects, nil
	}
	return project.OnlyConfigured(projects), nil
}
