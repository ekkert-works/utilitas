package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"text/tabwriter"

	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

// RunRun runs taskName across the projects affected by changedFiles, using the
// cache and runner, and writes a per-project status summary to out.
func RunRun(fsys fs.FS, changedFiles []string, runner task.Runner, store task.CacheStore, taskName string, limit int, out io.Writer, asJSON bool) error {
	projects, err := project.Discover(fsys)
	if err != nil {
		return err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return err
	}
	keys, err := task.CacheKeys(fsys, g, projects, taskName)
	if err != nil {
		return err
	}

	toRun := selectByName(projects, affected.Affected(projects, g, changedFiles))
	results := task.Run(task.RunRequest{
		Runner:   runner,
		Graph:    g,
		Projects: toRun,
		Task:     taskName,
		Limit:    limit,
		Cache:    store,
		Keys:     keys,
	})

	if err := writeSummary(out, results, asJSON); err != nil {
		return err
	}
	return runOutcome(results)
}

func writeSummary(out io.Writer, results []task.ProjectResult, asJSON bool) error {
	if asJSON {
		return writeRunJSON(out, results)
	}
	return writeRunText(out, results)
}

// runOutcome reports a failure when any project's task did not succeed, so the
// command exits non-zero. The summary has already been written, so the error
// only carries which projects failed.
func runOutcome(results []task.ProjectResult) error {
	var failures []string
	for _, r := range results {
		if !succeeded(r) {
			failures = append(failures, r.Project.Name)
		}
	}
	if len(failures) == 0 {
		return nil
	}
	return fmt.Errorf("%d of %d projects failed: %s", len(failures), len(results), strings.Join(failures, ", "))
}

// succeeded reports whether a project's task passed. A cached result counts as
// success; a skipped project does not, because a dependency of it failed.
func succeeded(r task.ProjectResult) bool {
	return r.Err == nil && !r.Skipped && r.Result.ExitCode == 0
}

// selectByName returns the projects whose names are in want, in discovery order.
func selectByName(all []project.Project, want []string) []project.Project {
	wanted := make(map[string]bool, len(want))
	for _, name := range want {
		wanted[name] = true
	}

	var selected []project.Project
	for _, p := range all {
		if wanted[p.Name] {
			selected = append(selected, p)
		}
	}
	return selected
}

// statusOf names the outcome of a project's task for display.
func statusOf(r task.ProjectResult) string {
	switch {
	case r.Skipped:
		return "skipped"
	case r.Err != nil:
		return "error"
	case r.Cached:
		return "cached"
	case r.Result.ExitCode != 0:
		return "failed"
	default:
		return "ok"
	}
}

func writeRunText(out io.Writer, results []task.ProjectResult) error {
	writer := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "PROJECT\tSTATUS\tEXIT")
	for _, r := range results {
		fmt.Fprintf(writer, "%s\t%s\t%d\n", r.Project.Name, statusOf(r), r.Result.ExitCode)
	}
	return writer.Flush()
}

// runView is the JSON shape of a project's run outcome.
type runView struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	ExitCode int    `json:"exitCode"`
}

func writeRunJSON(out io.Writer, results []task.ProjectResult) error {
	views := make([]runView, len(results))
	for i, r := range results {
		views[i] = runView{Name: r.Project.Name, Status: statusOf(r), ExitCode: r.Result.ExitCode}
	}

	encoded, err := json.MarshalIndent(views, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(encoded))
	return err
}
