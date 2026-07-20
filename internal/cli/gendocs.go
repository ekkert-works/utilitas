package cli

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

// RunGenDocs writes markdown reference docs for the whole command tree rooted at
// root into dir, one file per command. Hidden commands are skipped by cobra's
// tree generator, so gen-docs does not document itself.
func RunGenDocs(logger *slog.Logger, root *cobra.Command, dir string) error {
	logger = loggerOrDiscard(logger)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	if err := doc.GenMarkdownTree(root, dir); err != nil {
		return err
	}

	logger.Info("generated docs", "dir", dir)
	return nil
}
