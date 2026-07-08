package cli

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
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
			mode, err := project.ReadVersioningMode(a.workspace())
			if err != nil {
				return err
			}
			commits, opts, err := resolveRelease(a.root, changelogBase, mode, changelogAll)
			if err != nil {
				return err
			}
			return RunChangelog(a.logger(cmd.ErrOrStderr()), a.root, commits, cmd.OutOrStdout(), changelogAll, opts...)
		},
	}
	changelogCmd.Flags().BoolVar(&changelogAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	changelogCmd.Flags().StringVar(&changelogBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	return changelogCmd
}

// RunChangelog computes the changelog sections implied by the commits for the
// managed projects and prepends each to that project's CHANGELOG.md under root. By
// default only opted-in projects are managed; includeAll considers every
// discovered project.
func RunChangelog(logger *slog.Logger, root string, commits []version.Commit, out io.Writer, includeAll bool, opts ...usecases.ReleaseOption) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	fsys := os.DirFS(root)
	changelogs, err := usecases.PlanChangelogs(fsys, commits, includeAll, opts...)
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
