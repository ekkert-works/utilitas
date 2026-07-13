package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/ekkert/utilitas/internal/bootstrap"
	"github.com/ekkert/utilitas/internal/usecases"
)

// RunBootstrapRepo scaffolds a new monorepo named name under root: it writes the
// pending root files and reports what it did. It never overwrites an existing
// file. goVersion is written into go.work.
func RunBootstrapRepo(root, name, goVersion string, dryRun bool, out io.Writer) error {
	actions, err := usecases.BootstrapRepo(os.DirFS(root), name, goVersion)
	if err != nil {
		return err
	}
	return applyBootstrap(out, root, actions)
}

func applyBootstrap(out io.Writer, root string, actions []bootstrap.Action) error {
	for _, action := range actions {
		if !action.Pending {
			fmt.Fprintf(out, "  skip    %s (%s)\n", action.Description, action.Path)
			continue
		}
		if err := writeUnder(root, action.Path, action.Content); err != nil {
			return err
		}
		fmt.Fprintf(out, "  create  %s (%s)\n", action.Description, action.Path)
	}
	return nil
}
