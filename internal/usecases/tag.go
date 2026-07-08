package usecases

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/version"
)

// PlanTags computes the tag each released project gets from the commits, named
// <project>@<version>. By default only opted-in projects are managed; includeAll
// considers every discovered project.
func PlanTags(fsys fs.FS, commits []version.Commit, includeAll bool, opts ...ReleaseOption) ([]version.Tag, error) {
	projects, err := ListProjects(fsys, includeAll)
	if err != nil {
		return nil, err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return nil, err
	}
	entries, err := planEntries(projects, g, commits, newReleaseConfig(opts))
	if err != nil {
		return nil, err
	}
	return version.Tags(entries), nil
}
