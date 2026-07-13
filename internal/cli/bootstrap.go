package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/ekkert/utilitas/internal/bootstrap"
	"github.com/ekkert/utilitas/internal/usecases"
)

// resolveModulePath resolves the module path for an app named name. An explicit
// --module prefix wins; otherwise the prefix is derived from the origin git
// remote. It errors when neither is available. The app name is the final path
// segment in both cases.
func resolveModulePath(name, moduleFlag string, originRemote func() (string, bool, error)) (string, error) {
	prefix := moduleFlag
	if prefix == "" {
		url, found, err := originRemote()
		if err != nil {
			return "", err
		}
		if !found {
			return "", fmt.Errorf("no origin git remote to derive a module path for %q; set one or pass --module", name)
		}
		prefix, err = bootstrap.ModulePrefixFromRemote(url)
		if err != nil {
			return "", err
		}
	}
	return prefix + "/" + name, nil
}

// RunBootstrapRepo scaffolds a new monorepo named name under root: it writes the
// pending root files and reports what it did. It never overwrites an existing
// file. goVersion is written into go.work.
func RunBootstrapRepo(root, name, goVersion string, dryRun bool, out io.Writer) error {
	actions, err := usecases.BootstrapRepo(os.DirFS(root), name, goVersion)
	if err != nil {
		return err
	}
	return applyBootstrap(out, root, actions, dryRun)
}

// RunBootstrapApp scaffolds a Go application named name under root with module
// path modulePath: it writes the hexagonal skeleton, registers the app in the
// root go.work, and reports what it did. It never overwrites an existing file.
func RunBootstrapApp(root, name, modulePath, goVersion string, dryRun bool, out io.Writer) error {
	actions, err := usecases.BootstrapApp(os.DirFS(root), name, modulePath, goVersion)
	if err != nil {
		return err
	}
	return applyBootstrap(out, root, actions, dryRun)
}

func applyBootstrap(out io.Writer, root string, actions []bootstrap.Action, dryRun bool) error {
	for _, action := range actions {
		switch {
		case !action.Pending:
			fmt.Fprintf(out, "  skip    %s (%s)\n", action.Description, action.Path)
		case dryRun:
			fmt.Fprintf(out, "  plan    %s (%s)\n", action.Description, action.Path)
		default:
			if err := writeUnder(root, action.Path, action.Content); err != nil {
				return err
			}
			fmt.Fprintf(out, "  create  %s (%s)\n", action.Description, action.Path)
		}
	}
	return nil
}
