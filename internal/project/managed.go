package project

import "io/fs"

// Managed discovers the workspace's projects and returns the set utilitas
// manages. By default that is the projects that opted in with a utilitas.yaml;
// includeAll returns every discovered project.
func Managed(fsys fs.FS, includeAll bool) ([]Project, error) {
	projects, err := Discover(fsys)
	if err != nil {
		return nil, err
	}
	if includeAll {
		return projects, nil
	}
	return OnlyConfigured(projects), nil
}
