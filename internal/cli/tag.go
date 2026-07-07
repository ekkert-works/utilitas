package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/version"
)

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
