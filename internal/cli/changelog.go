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
)

const changelogFile = "CHANGELOG.md"

// RunChangelog reads the cached project manifest (scanning to populate it on a
// miss), computes the version plan implied by the commits, and prepends a
// release section to each released project's CHANGELOG.md under root.
func RunChangelog(logger *slog.Logger, root string, store project.ManifestStore, commits []version.Commit, out io.Writer) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	fsys := os.DirFS(root)
	projects, err := project.LoadOrDiscover(store, fsys)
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

	changelogs := version.Changelog(projects, entries, commits)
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
