package cli

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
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

const changelogFile = "CHANGELOG.md"

// RunChangelog computes the version plan implied by the commits for the managed
// projects and prepends a release section to each released project's CHANGELOG.md
// under root. By default only opted-in projects are managed; includeAll considers
// every discovered project.
func RunChangelog(logger *slog.Logger, root string, commits []version.Commit, out io.Writer, includeAll bool, opts ...ReleaseOption) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	cfg := newReleaseConfig(opts)
	fsys := os.DirFS(root)
	projects, err := managedProjects(fsys, includeAll)
	if err != nil {
		return err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return err
	}
	entries, err := planEntries(projects, g, commits, cfg)
	if err != nil {
		return err
	}

	changelogs := changelogFor(projects, entries, commits, cfg)
	for _, c := range changelogs {
		if err := writeChangelog(out, root, c); err != nil {
			return err
		}
	}
	logger.Info("wrote changelogs", "files", len(changelogs), "durationMs", time.Since(start).Milliseconds())
	return nil
}

func writeChangelog(out io.Writer, root string, c version.ProjectChangelog) error {
	rel := filepath.Join(c.Project.Root, changelogFile)
	full := filepath.Join(root, filepath.FromSlash(rel))

	existing, err := readIfExists(full)
	if err != nil {
		return err
	}
	merged := version.MergeIntoChangelog(existing, c.Section)
	if err := os.WriteFile(full, []byte(merged), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(out, "wrote %s\n", filepath.ToSlash(rel))
	return nil
}

func readIfExists(path string) (string, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return string(data), nil
}
