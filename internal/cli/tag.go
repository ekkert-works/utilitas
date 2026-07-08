package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
	"github.com/spf13/cobra"
)

func init() { register(newTagCommand) }

func newTagCommand(a *app) *cobra.Command {
	var (
		tagAll  bool
		tagBase string
	)
	tagCmd := &cobra.Command{
		Use:   "tag",
		Short: "Create an annotated git tag for each released project",
		RunE: func(cmd *cobra.Command, _ []string) error {
			mode, err := project.ReadVersioningMode(a.workspace())
			if err != nil {
				return err
			}
			commits, opts, err := resolveRelease(a.root, tagBase, mode, tagAll)
			if err != nil {
				return err
			}
			return RunTag(a.logger(cmd.ErrOrStderr()), a.workspace(), commits, a.createTag, cmd.OutOrStdout(), tagAll, opts...)
		},
	}
	tagCmd.Flags().BoolVar(&tagAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	tagCmd.Flags().StringVar(&tagBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	return tagCmd
}

// RunTag computes the version plan implied by the commits for the managed
// projects and creates a git tag for each released project through createTag. By
// default only opted-in projects are managed; includeAll considers every
// discovered project.
func RunTag(logger *slog.Logger, fsys fs.FS, commits []version.Commit, createTag func(name, message string) error, out io.Writer, includeAll bool, opts ...ReleaseOption) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	projects, err := managedProjects(fsys, includeAll)
	if err != nil {
		return err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return err
	}
	entries, err := planEntries(projects, g, commits, newReleaseConfig(opts))
	if err != nil {
		return err
	}

	tags := version.Tags(entries)
	for _, tag := range tags {
		if err := createTag(tag.Name, tag.Message); err != nil {
			return err
		}
		fmt.Fprintf(out, "created %s\n", tag.Name)
	}
	logger.Info("created tags", "tags", len(tags), "durationMs", time.Since(start).Milliseconds())
	return nil
}
