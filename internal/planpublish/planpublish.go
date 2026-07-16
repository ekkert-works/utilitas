// Package planpublish computes and applies the publish action for each managed
// project.
package planpublish

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/publish"
)

// PlanPublish computes the publish action for each managed project: the registry
// its ecosystem publishes to and the version to publish. By default only opted-in
// projects are managed; includeAll considers every discovered project.
func PlanPublish(fsys fs.FS, includeAll bool) ([]publish.Action, error) {
	projects, err := project.Managed(fsys, includeAll)
	if err != nil {
		return nil, err
	}
	return publish.Plan(fsys, projects)
}

// ApplyPublish publishes each Node or Python action through the publisher for its
// ecosystem, and returns the applied actions and how many it published per
// registry. Each published action carries the version the publisher reported, so a
// dynamic version resolved at build time reaches the caller. A Go action is
// published by its pushed tag, and any other ecosystem is not yet supported, so
// neither is published here.
func ApplyPublish(publishers map[publish.Kind]publish.Publisher, actions []publish.Action) ([]publish.Action, map[publish.Kind]int, error) {
	counts := map[publish.Kind]int{}
	applied := make([]publish.Action, len(actions))
	for i, a := range actions {
		applied[i] = a
		switch a.Kind {
		case publish.Npm, publish.Pypi:
			version, err := publishers[a.Kind].Publish(a.Project, a.Version)
			if err != nil {
				return applied, counts, err
			}
			applied[i].Version = version
			counts[a.Kind]++
		}
	}
	return applied, counts, nil
}
