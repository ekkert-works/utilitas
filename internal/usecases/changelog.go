package usecases

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

// PlanChangelogs computes the changelog section each released project gets,
// resolving the commit ranges from source according to the workspace's versioning
// mode. By default only opted-in projects are managed; includeAll considers every
// discovered project.
func PlanChangelogs(fsys fs.FS, base string, includeAll bool, source CommitSource) ([]version.ProjectChangelog, error) {
	projects, err := project.Managed(fsys, includeAll)
	if err != nil {
		return nil, err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return nil, err
	}
	cfg, commits, err := resolveReleaseRanges(fsys, projects, base, source)
	if err != nil {
		return nil, err
	}
	entries, err := planEntries(projects, g, commits, cfg)
	if err != nil {
		return nil, err
	}
	return changelogFor(projects, entries, commits, cfg), nil
}
