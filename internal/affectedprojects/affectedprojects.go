// Package affectedprojects computes the managed projects reached by a change set.
package affectedprojects

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// Affected returns the managed projects reached by the change set: those whose
// own files changed and those that transitively depend on one. A changed file
// matching a global dependency marks every managed project affected. By default
// only opted-in projects are considered; includeAll considers every discovered
// project.
func Affected(fsys fs.FS, changedFiles []string, includeAll bool) ([]string, error) {
	projects, err := project.Managed(fsys, includeAll)
	if err != nil {
		return nil, err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return nil, err
	}
	globalDependencies, err := project.ReadGlobalDependencies(fsys)
	if err != nil {
		return nil, err
	}
	return affected.Affected(projects, g, changedFiles, globalDependencies), nil
}
