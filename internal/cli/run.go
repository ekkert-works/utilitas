package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
	"github.com/spf13/cobra"
)

func init() { register(newRunCommand) }

func newRunCommand(a *app) *cobra.Command {
	var (
		runJSON        bool
		runAll         bool
		runFiles       []string
		runCommitted   bool
		runStaged      bool
		runUncommitted bool
		runBase        string
		runTo          string
		runJobs        int
		runTimeout     time.Duration
		runContinue    bool
	)
	runCmd := &cobra.Command{
		Use:   "run <task>",
		Short: "Run a task across affected projects with caching and parallelism",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			changed, err := changedFiles(a.root, changeSourceFlags{files: runFiles, base: runBase, to: runTo, committed: runCommitted, staged: runStaged, uncommitted: runUncommitted}, cmd.InOrStdin())
			if err != nil {
				return err
			}
			return RunRun(cmd.Context(), a.logger(cmd.ErrOrStderr()), a.workspace(), changed, a.runner(), a.cache(), args[0], runJobs, runTimeout, runContinue, cmd.OutOrStdout(), runJSON, runAll)
		},
	}
	runCmd.Flags().BoolVar(&runJSON, "json", false, "emit JSON")
	runCmd.Flags().BoolVar(&runAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	runCmd.Flags().StringSliceVar(&runFiles, "files", nil, "use this explicit list of changed files instead of a git diff (repeat or comma-separate; - reads newline-separated paths from stdin)")
	runCmd.Flags().StringVar(&runBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	runCmd.Flags().StringVar(&runTo, "to", "", "compare up to this ref instead of the working tree (a commit-to-commit diff)")
	runCmd.Flags().BoolVar(&runCommitted, "committed", false, "scope to changes committed on the branch (merge-base to HEAD), ignoring the working tree")
	runCmd.Flags().BoolVar(&runStaged, "staged", false, "scope to changes staged in the index (compared against HEAD)")
	runCmd.Flags().BoolVar(&runUncommitted, "uncommitted", false, "scope to uncommitted changes in the working tree (compared against HEAD)")
	runCmd.Flags().IntVar(&runJobs, "jobs", runtime.NumCPU(), "max concurrent tasks")
	runCmd.Flags().DurationVar(&runTimeout, "timeout", 0, "per-task timeout, for example 30s or 5m (0 disables it)")
	runCmd.Flags().BoolVar(&runContinue, "continue", false, "keep running a project's task even when a dependency's task failed, instead of skipping it")
	return runCmd
}

// RunRun runs taskName across the projects affected by changedFiles, using the
// cache and runner, and writes a per-project status summary to out. It logs
// per-project and run-summary telemetry to logger; a nil logger disables it.
// By default only opted-in projects (those that declare a utilitas.yaml) are
// managed; the rest are neither hashed nor run. includeAll manages every
// discovered project.
func RunRun(ctx context.Context, logger *slog.Logger, fsys fs.FS, changedFiles []string, runner task.Runner, store task.CacheStore, taskName string, limit int, timeout time.Duration, continueOnFailure bool, out io.Writer, asJSON, includeAll bool) error {
	logger = loggerOrDiscard(logger)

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
	// Hash only what a run can touch: the affected projects and everything they
	// transitively depend on. A dependency's key folds into its dependents', so
	// the closure is enough for correct keys, and the untouched majority of a
	// large workspace is never read. See docs/adr/0006.
	affectedNames := affected.Affected(projects, g, changedFiles, globalDependencies)
	toRun := selectByName(projects, affectedNames)
	keys, err := task.CacheKeys(fsys, g, selectByName(projects, g.DependencyClosure(affectedNames)), taskName)
	if err != nil {
		return err
	}

	// Stream task output live in text mode; JSON output stays machine-clean.
	var stream func(project.Project) io.Writer
	if !asJSON {
		stream = prefixStreams(out)
	}
	start := time.Now()
	results := task.Run(ctx, task.RunRequest{
		Runner:   runner,
		Graph:    g,
		Projects: toRun,
		Task:     taskName,
		Limit:             limit,
		Timeout:           timeout,
		ContinueOnFailure: continueOnFailure,
		Cache:             store,
		Keys:     keys,
		Start:    func(p project.Project) { logStart(logger, taskName, p) },
		Report:   func(r task.ProjectResult) { logProject(logger, taskName, r) },
		Stream:   stream,
	})
	logRunSummary(logger, taskName, results, time.Since(start))

	color := colorEnabled(out, os.Getenv("NO_COLOR"))
	if err := writeSummary(out, results, asJSON, color); err != nil {
		return err
	}
	return runOutcome(results)
}

// logStart records that a project's task is about to run, for live progress.
func logStart(logger *slog.Logger, taskName string, p project.Project) {
	logger.Info("task started", "task", taskName, "project", p.Name)
}

// logProject records one project's outcome as it finishes.
func logProject(logger *slog.Logger, taskName string, r task.ProjectResult) {
	logger.Info("task finished",
		"task", taskName,
		"project", r.Project.Name,
		"status", statusOf(r),
		"cached", r.Cached,
		"exitCode", r.Result.ExitCode,
		"durationMs", r.Duration.Milliseconds(),
	)
}

// logRunSummary records the totals once the whole run has finished.
func logRunSummary(logger *slog.Logger, taskName string, results []task.ProjectResult, elapsed time.Duration) {
	var ran, cached, skipped, failed, notask int
	for _, r := range results {
		switch {
		case r.NoTask:
			notask++
		case r.Skipped:
			skipped++
		case !succeeded(r):
			failed++
		case r.Cached:
			cached++
		default:
			ran++
		}
	}
	logger.Info("run finished",
		"task", taskName,
		"total", len(results),
		"ran", ran,
		"cached", cached,
		"skipped", skipped,
		"notask", notask,
		"failed", failed,
		"cacheHitPct", cacheHitPercent(cached, ran+cached+failed),
		"durationMs", elapsed.Milliseconds(),
	)
}

// cacheHitPercent is the share of cache-eligible projects served from the cache,
// rounded to a whole percent. Skipped projects never consult the cache, so they
// are excluded from the denominator.
func cacheHitPercent(cached, eligible int) int {
	if eligible == 0 {
		return 0
	}
	return cached * 100 / eligible
}

func writeSummary(out io.Writer, results []task.ProjectResult, asJSON, color bool) error {
	if asJSON {
		return writeRunJSON(out, results)
	}
	return writeRunText(out, results, color)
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
	case r.NoTask:
		return "n/a"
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

// writeRunText prints the per-project summary as an aligned table. Column widths
// are computed from the plain status words, so coloring a status (which adds
// invisible ANSI bytes) never disturbs the EXIT column. A tabwriter cannot do
// this: it counts the escape bytes toward the cell width.
func writeRunText(out io.Writer, results []task.ProjectResult, color bool) error {
	nameWidth := len("PROJECT")
	statusWidth := len("STATUS")
	statuses := make([]string, len(results))
	for i, r := range results {
		statuses[i] = statusOf(r)
		nameWidth = max(nameWidth, len(r.Project.Name))
		statusWidth = max(statusWidth, len(statuses[i]))
	}

	if _, err := fmt.Fprintf(out, "%-*s  %-*s  %s\n", nameWidth, "PROJECT", statusWidth, "STATUS", "EXIT"); err != nil {
		return err
	}
	for i, r := range results {
		status := statuses[i]
		padding := strings.Repeat(" ", statusWidth-len(status))
		if color {
			status = paint(status, statusColor(status))
		}
		if _, err := fmt.Fprintf(out, "%-*s  %s%s  %d\n", nameWidth, r.Project.Name, status, padding, r.Result.ExitCode); err != nil {
			return err
		}
	}
	return writeFailureDetails(out, results)
}

// writeFailureDetails prints the execution error of each project whose command
// could not run, the one failure mode the live stream never shows. A command
// that ran and exited non-zero already streamed its output, so it is not repeated.
func writeFailureDetails(out io.Writer, results []task.ProjectResult) error {
	for _, r := range results {
		detail := failureDetail(r)
		if detail == "" {
			continue
		}
		if _, err := fmt.Fprintf(out, "\n%s %s:\n%s\n", r.Project.Name, statusOf(r), detail); err != nil {
			return err
		}
	}
	return nil
}

// failureDetail returns the diagnostics for a failed task: the execution error
// when the command could not run. A command that ran and exited non-zero has
// already shown its output through the live stream, so it is not repeated here.
// It is empty for a project that passed, was skipped, or only failed on exit code.
func failureDetail(r task.ProjectResult) string {
	if r.Err != nil {
		return r.Err.Error()
	}
	return ""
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
