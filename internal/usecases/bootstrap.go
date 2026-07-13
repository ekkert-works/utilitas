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

// BootstrapApp plans the hexagonal skeleton for a Go application named name with
// module path modulePath, reading fsys to leave existing files untouched and to
// register the app in the root go.work. goVersion is written into go.mod.
func BootstrapApp(fsys fs.FS, name, modulePath, goVersion string) ([]bootstrap.Action, error) {
	return bootstrap.PlanApp(fsys, name, modulePath, goVersion)
}
