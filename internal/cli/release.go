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

func init() { register(newReleaseCommand) }

func newReleaseCommand(a *app) *cobra.Command {
	var (
		releaseAll   bool
		releaseWrite bool
		releasePush  bool
		releaseBase  string
	)
	releaseCmd := &cobra.Command{
		Use:   "release",
		Short: "Release affected projects: bump versions, write changelogs, commit, and tag",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunRelease(a.logger(cmd.ErrOrStderr()), a.workspace(), releaseBase, a.commitSource(), cmd.OutOrStdout(), releaseAll, releaseWrite, releasePush, a.releaseEffects())
		},
	}
	releaseCmd.Flags().BoolVar(&releaseAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	releaseCmd.Flags().BoolVar(&releaseWrite, "write", false, "apply the release: write versions and changelogs, commit, and tag")
	releaseCmd.Flags().BoolVar(&releasePush, "push", false, "push the release commit and tags to origin (requires --write)")
	releaseCmd.Flags().StringVar(&releaseBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	return releaseCmd
}

// RunRelease is the one-stop-shop release: it computes the version plan once and
// drives every release output from it, resolving the commit ranges from source
// according to the workspace's versioning mode. By default it previews the plan
// and changes nothing; write applies it (version write-back, changelogs, one
// release commit, then a tag per released project) and push publishes the result.
func RunRelease(logger *slog.Logger, fsys fs.FS, base string, source usecases.CommitSource, out io.Writer, includeAll, write, push bool, effects usecases.ReleaseEffects) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	result, err := usecases.Release(fsys, base, includeAll, write, push, effects, source)
	if err != nil {
		return err
	}
	if len(result.Entries) == 0 {
		fmt.Fprintln(out, "nothing to release")
		return nil
	}
	if !write {
		return writeReleasePreview(out, result)
	}

	for _, f := range result.Files {
		fmt.Fprintf(out, "wrote %s\n", f)
	}
	fmt.Fprintf(out, "committed %s\n", result.CommitSubject)
	for _, tag := range result.Tags {
		fmt.Fprintf(out, "created %s\n", tag.Name)
	}
	if result.Pushed {
		fmt.Fprintln(out, "pushed to origin")
	}

	logger.Info("released", "projects", len(result.Entries), "tagged", len(result.Tags), "pushed", result.Pushed, "durationMs", time.Since(start).Milliseconds())
	return nil
}

// writeReleasePreview prints the version plan followed by the concrete actions a
// --write run would take: the files it would write, the commit it would make, and
// the tags it would create.
func writeReleasePreview(out io.Writer, result usecases.ReleaseResult) error {
	if err := writeVersionText(out, result.Entries); err != nil {
		return err
	}

	fmt.Fprintln(out, "\nWould write:")
	for _, f := range result.Files {
		fmt.Fprintf(out, "  %s\n", f)
	}
	fmt.Fprintf(out, "Would commit: %s\n", result.CommitSubject)
	fmt.Fprintln(out, "Would tag:")
	for _, tag := range result.Tags {
		fmt.Fprintf(out, "  %s\n", tag.Name)
	}
	return nil
}
