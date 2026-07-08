package usecases

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/graph"
)

// BuildGraph discovers the managed projects and builds their dependency graph. By
// default only opted-in projects are considered; includeAll considers every
// discovered project.
func BuildGraph(fsys fs.FS, includeAll bool) (*graph.Graph, error) {
	projects, err := ListProjects(fsys, includeAll)
	if err != nil {
		return nil, err
	}
	return graph.Build(projects)
}
