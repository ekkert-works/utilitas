package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// RunAffected discovers the managed projects, builds their graph, and writes the
// projects reached by the given changed files to out. By default only opted-in
// projects are managed; includeAll considers every discovered project.
func RunAffected(logger *slog.Logger, fsys fs.FS, changedFiles []string, out io.Writer, asJSON, includeAll bool) error {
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
	globalDependencies, err := project.ReadGlobalDependencies(fsys)
	if err != nil {
		return err
	}

	names := affected.Affected(projects, g, changedFiles, globalDependencies)
	logger.Info("computed affected projects", "affected", len(names), "changed", len(changedFiles), "durationMs", time.Since(start).Milliseconds())
	if asJSON {
		return writeNamesJSON(out, names)
	}
	return writeNamesText(out, names)
}

func writeNamesText(out io.Writer, names []string) error {
	for _, name := range names {
		if _, err := fmt.Fprintln(out, name); err != nil {
			return err
		}
	}
	return nil
}

func writeNamesJSON(out io.Writer, names []string) error {
	if names == nil {
		names = []string{}
	}
	encoded, err := json.MarshalIndent(names, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(encoded))
	return err
}
