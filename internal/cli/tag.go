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
)

// RunTag discovers projects, computes the version plan implied by the commits,
// and creates a git tag for each released project through createTag.
func RunTag(logger *slog.Logger, fsys fs.FS, commits []version.Commit, createTag func(name, message string) error, out io.Writer) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	projects, err := project.Discover(fsys)
	if err != nil {
		return err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return err
	}
	entries, err := version.Plan(projects, g, commits)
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
