package usecases

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/version"
)

// PlanChangelogs computes the changelog section each released project gets from
// the commits. By default only opted-in projects are managed; includeAll
// considers every discovered project.
func PlanChangelogs(fsys fs.FS, commits []version.Commit, includeAll bool, opts ...ReleaseOption) ([]version.ProjectChangelog, error) {
	projects, err := ListProjects(fsys, includeAll)
	if err != nil {
		return nil, err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return nil, err
	}
	cfg := newReleaseConfig(opts)
	entries, err := planEntries(projects, g, commits, cfg)
	if err != nil {
		return nil, err
	}
	return changelogFor(projects, entries, commits, cfg), nil
}
