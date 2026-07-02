package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/project"
)

// RunDiscover scans the workspace and writes the discovered project list to the
// manifest store, overwriting any previous one. It is the explicit refresh that
// the read commands rely on: they reuse the manifest until discover reruns.
func RunDiscover(logger *slog.Logger, fsys fs.FS, store project.ManifestStore, out io.Writer) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	projects, err := project.Discover(fsys)
	if err != nil {
		return err
	}
	if err := store.Save(projects); err != nil {
		return err
	}
	logger.Info("discovered projects", "count", len(projects), "durationMs", time.Since(start).Milliseconds())

	fmt.Fprintf(out, "discovered %d projects\n", len(projects))
	return nil
}
