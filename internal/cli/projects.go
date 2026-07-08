package cli

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/usecases"
)

// managedProjects discovers the workspace's projects through the ListProjects use
// case. By default it keeps only the opted-in projects; includeAll returns every
// discovered project. It is the bridge the commands not yet on their own use case
// still discover through.
func managedProjects(fsys fs.FS, includeAll bool) ([]project.Project, error) {
	return usecases.ListProjects(fsys, includeAll)
}
