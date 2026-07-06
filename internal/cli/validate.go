package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"
)

// RunValidate checks the workspace configuration and writes a one-line summary to
// out on success. Discovering the managed projects strict-decodes every
// utilitas.yaml, so a bad config surfaces here. It fails fast: the first error is
// returned and nothing further is checked.
func RunValidate(logger *slog.Logger, fsys fs.FS, out io.Writer) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	projects, err := managedProjects(fsys, false)
	if err != nil {
		return err
	}
	logger.Info("validated workspace", "projects", len(projects), "durationMs", time.Since(start).Milliseconds())

	_, err = fmt.Fprintf(out, "utilitas.yaml valid: %d project(s)\n", len(projects))
	return err
}
