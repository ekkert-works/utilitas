package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// RunValidate checks the workspace configuration and writes a one-line summary to
// out on success. It reads the root workspace config, discovers the managed
// projects (which strict-decodes every utilitas.yaml), and builds the dependency
// graph (which rejects unknown or cyclic depends_on). It fails fast: the first
// error is returned and nothing further is checked.
func RunValidate(logger *slog.Logger, fsys fs.FS, out io.Writer) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	if _, err := project.ReadGlobalDependencies(fsys); err != nil {
		return err
	}
	projects, err := managedProjects(fsys, false)
	if err != nil {
		return err
	}
	if _, err := graph.Build(projects); err != nil {
		return err
	}
	logger.Info("validated workspace", "projects", len(projects), "durationMs", time.Since(start).Milliseconds())

	_, err = fmt.Fprintf(out, "utilitas.yaml valid: %d project(s)\n", len(projects))
	return err
}
