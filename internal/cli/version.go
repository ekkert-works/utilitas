package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"text/tabwriter"
	"time"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

// RunVersion reads the cached project manifest (scanning to populate it on a
// miss) and writes the version plan implied by the given commits to out.
func RunVersion(logger *slog.Logger, fsys fs.FS, store project.ManifestStore, commits []version.Commit, out io.Writer, asJSON bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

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
	logger.Info("planned version changes", "entries", len(entries), "durationMs", time.Since(start).Milliseconds())

	if asJSON {
		return writeVersionJSON(out, entries)
	}
	return writeVersionText(out, entries)
}

func writeVersionText(out io.Writer, entries []version.PlanEntry) error {
	writer := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "PROJECT\tBUMP\tCURRENT\tNEXT")
	for _, e := range entries {
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\n", e.Project.Name, e.Bump, e.Current, e.Next)
	}
	return writer.Flush()
}

// versionView is the JSON shape of a planned version change.
type versionView struct {
	Name    string `json:"name"`
	Bump    string `json:"bump"`
	Current string `json:"current"`
	Next    string `json:"next"`
}

func writeVersionJSON(out io.Writer, entries []version.PlanEntry) error {
	views := make([]versionView, len(entries))
	for i, e := range entries {
		views[i] = versionView{Name: e.Project.Name, Bump: e.Bump.String(), Current: e.Current, Next: e.Next}
	}

	encoded, err := json.MarshalIndent(views, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(encoded))
	return err
}
