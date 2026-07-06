package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/publish"
)

// RunPublish publishes the managed projects to their ecosystem registries. By
// default it previews and publishes nothing; write applies it. A Node project is
// published through the Publisher port, a Go project is reported as already
// published by its pushed tag, and any other ecosystem is reported as not yet
// supported.
func RunPublish(logger *slog.Logger, fsys fs.FS, publisher publish.Publisher, out io.Writer, includeAll, write bool) error {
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
	return applyPublish(logger, publisher, out, actions, start)
}

// writePublishPreview describes what a --write run would do for each action,
// changing nothing.
func writePublishPreview(out io.Writer, actions []publish.Action) error {
	for _, a := range actions {
		switch a.Kind {
		case publish.Npm:
			fmt.Fprintf(out, "would publish %s@%s to npm\n", a.Project.Name, a.Version)
		case publish.GoTag:
			fmt.Fprintf(out, "%s is published via its tag\n", a.Project.Name)
		default:
			fmt.Fprintf(out, "would skip %s: publishing %s is not yet supported\n", a.Project.Name, a.Project.Language)
		}
	}
	return nil
}

// applyPublish carries out each action: a Node project is published through the
// port, a Go project is reported as already published by its tag, and any other
// ecosystem is reported as skipped.
func applyPublish(logger *slog.Logger, publisher publish.Publisher, out io.Writer, actions []publish.Action, start time.Time) error {
	published := 0
	for _, a := range actions {
		switch a.Kind {
		case publish.Npm:
			if err := publisher.Publish(a.Project, a.Version); err != nil {
				return err
			}
			fmt.Fprintf(out, "published %s@%s\n", a.Project.Name, a.Version)
			published++
		case publish.GoTag:
			fmt.Fprintf(out, "%s published via tag\n", a.Project.Name)
		default:
			fmt.Fprintf(out, "skipped %s: publishing %s is not yet supported\n", a.Project.Name, a.Project.Language)
		}
	}
	logger.Info("published", "npm", published, "durationMs", time.Since(start).Milliseconds())
	return nil
}
