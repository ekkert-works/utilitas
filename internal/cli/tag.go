package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/usecases"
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
			return RunTag(a.logger(cmd.ErrOrStderr()), a.workspace(), tagBase, a.commitSource(), a.createTag, cmd.OutOrStdout(), tagAll)
		},
	}
	tagCmd.Flags().BoolVar(&tagAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	tagCmd.Flags().StringVar(&tagBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	return tagCmd
}

// RunTag computes the version plan for the managed projects and creates a git tag
// for each released project through createTag, resolving the commit ranges from
// source according to the workspace's versioning mode. By default only opted-in
// projects are managed; includeAll considers every discovered project.
func RunTag(logger *slog.Logger, fsys fs.FS, base string, source usecases.CommitSource, createTag func(name, message string) error, out io.Writer, includeAll bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	tags, err := usecases.PlanTags(fsys, base, includeAll, source)
	if err != nil {
		return err
	}
	for _, tag := range tags {
		if err := createTag(tag.Name, tag.Message); err != nil {
			return err
		}
		fmt.Fprintf(out, "created %s\n", tag.Name)
	}
	logger.Info("created tags", "tags", len(tags), "durationMs", time.Since(start).Milliseconds())
	return nil
}
