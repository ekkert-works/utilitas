package cli

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/spf13/cobra"
)

func init() { register(newChangelogCommand) }

func newChangelogCommand(a *app) *cobra.Command {
	var (
		changelogAll  bool
		changelogBase string
	)
	changelogCmd := &cobra.Command{
		Use:   "changelog",
		Short: "Write per-project CHANGELOG.md files from conventional commits",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunChangelog(a.logger(cmd.ErrOrStderr()), a.root, changelogBase, a.commitSource(), cmd.OutOrStdout(), changelogAll)
		},
	}
	changelogCmd.Flags().BoolVar(&changelogAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	changelogCmd.Flags().StringVar(&changelogBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	return changelogCmd
}

// RunChangelog computes the changelog sections for the managed projects and
// prepends each to that project's CHANGELOG.md under root, resolving the commit
// ranges from source according to the workspace's versioning mode. By default only
// opted-in projects are managed; includeAll considers every discovered project.
func RunChangelog(logger *slog.Logger, root string, base string, source usecases.CommitSource, out io.Writer, includeAll bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	fsys := os.DirFS(root)
	changelogs, err := usecases.PlanChangelogs(fsys, base, includeAll, source)
	if err != nil {
		return err
	}
	writeFile := func(rel, content string) error {
		return os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte(content), 0o644)
	}
	written, err := usecases.ApplyChangelogs(fsys, changelogs, writeFile)
	if err != nil {
		return err
	}
	for _, rel := range written {
		fmt.Fprintf(out, "wrote %s\n", rel)
	}
	logger.Info("wrote changelogs", "files", len(written), "durationMs", time.Since(start).Milliseconds())
	return nil
}
