package usecases

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/bootstrap"
)

// BootstrapRepo plans the root scaffold for a new monorepo named name, reading
// fsys to leave existing files untouched. goVersion is written into go.work.
func BootstrapRepo(fsys fs.FS, name, goVersion string) ([]bootstrap.Action, error) {
	return bootstrap.PlanRepo(fsys, name, goVersion)
}
