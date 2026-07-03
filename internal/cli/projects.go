package cli

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/project"
)

// managedProjects discovers the workspace's projects. By default it keeps only
// the projects that have opted in with a utilitas.yaml, the set utilitas
// manages; includeAll skips that filter and returns every discovered project.
func managedProjects(fsys fs.FS, includeAll bool) ([]project.Project, error) {
	projects, err := project.Discover(fsys)
	if err != nil {
		return nil, err
	}
	if includeAll {
		return projects, nil
	}
	return project.OnlyConfigured(projects), nil
}
