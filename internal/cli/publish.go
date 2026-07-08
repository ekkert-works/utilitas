package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/publish"
	"github.com/spf13/cobra"
)

func init() { register(newPublishCommand) }

func newPublishCommand(a *app) *cobra.Command {
	var (
		publishAll   bool
		publishWrite bool
	)
	publishCmd := &cobra.Command{
		Use:   "publish",
		Short: "Publish released projects to their package registries",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunPublish(a.logger(cmd.ErrOrStderr()), a.workspace(), a.publishers(), cmd.OutOrStdout(), publishAll, publishWrite)
		},
	}
	publishCmd.Flags().BoolVar(&publishAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	publishCmd.Flags().BoolVar(&publishWrite, "write", false, "apply the publish: upload each released project to its registry")
	return publishCmd
}

// RunPublish publishes the managed projects to their ecosystem registries. By
// default it previews and publishes nothing; write applies it. A Node or Python
// project is published through the Publisher port for its ecosystem, a Go project
// is reported as already published by its pushed tag, and any other ecosystem is
// reported as not yet supported.
func RunPublish(logger *slog.Logger, fsys fs.FS, publishers map[publish.Kind]publish.Publisher, out io.Writer, includeAll, write bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	projects, err := managedProjects(fsys, includeAll)
	if err != nil {
		return err
	}
	actions, err := publish.Plan(fsys, projects)
	if err != nil {
		return err
	}
	if len(actions) == 0 {
		fmt.Fprintln(out, "nothing to publish")
		return nil
	}

	if !write {
		return writePublishPreview(out, actions)
	}
	return applyPublish(logger, publishers, out, actions, start)
}

// writePublishPreview describes what a --write run would do for each action,
// changing nothing.
func writePublishPreview(out io.Writer, actions []publish.Action) error {
	for _, a := range actions {
		switch a.Kind {
		case publish.Npm:
			fmt.Fprintf(out, "would publish %s@%s to npm\n", a.Project.Name, a.Version)
		case publish.Pypi:
			fmt.Fprintf(out, "would publish %s@%s to PyPI\n", a.Project.Name, a.Version)
		case publish.GoTag:
			fmt.Fprintf(out, "%s is published via its tag\n", a.Project.Name)
		default:
			fmt.Fprintf(out, "would skip %s: publishing %s is not yet supported\n", a.Project.Name, a.Project.Language)
		}
	}
	return nil
}

// applyPublish carries out each action: a Node or Python project is published
// through its ecosystem's port, a Go project is reported as already published by
// its tag, and any other ecosystem is reported as skipped.
func applyPublish(logger *slog.Logger, publishers map[publish.Kind]publish.Publisher, out io.Writer, actions []publish.Action, start time.Time) error {
	counts := map[publish.Kind]int{}
	for _, a := range actions {
		switch a.Kind {
		case publish.Npm, publish.Pypi:
			if err := publishers[a.Kind].Publish(a.Project, a.Version); err != nil {
				return err
			}
			fmt.Fprintf(out, "published %s@%s\n", a.Project.Name, a.Version)
			counts[a.Kind]++
		case publish.GoTag:
			fmt.Fprintf(out, "%s published via tag\n", a.Project.Name)
		default:
			fmt.Fprintf(out, "skipped %s: publishing %s is not yet supported\n", a.Project.Name, a.Project.Language)
		}
	}
	logger.Info("published", "npm", counts[publish.Npm], "pypi", counts[publish.Pypi], "durationMs", time.Since(start).Milliseconds())
	return nil
}
