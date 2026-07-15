package usecases

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

// PlanTags computes the tag each released project gets, named <project>@<version>,
// resolving the commit ranges from source according to the workspace's versioning
// mode. By default only opted-in projects are managed; includeAll considers every
// discovered project.
func PlanTags(fsys fs.FS, base string, includeAll bool, source CommitSource) ([]version.Tag, error) {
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
	return version.Tags(entries), nil
}
