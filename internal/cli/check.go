package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"time"

	"github.com/ekkert/utilitas/internal/constraints"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/spf13/cobra"
)

func init() { register(newCheckCommand) }

func newCheckCommand(a *app) *cobra.Command {
	var checkJSON bool
	checkCmd := &cobra.Command{
		Use:   "check",
		Short: "Lint the workspace: dependency cycles and constraint rules",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunCheck(a.logger(cmd.ErrOrStderr()), a.workspace(), cmd.OutOrStdout(), checkJSON)
		},
	}
	checkCmd.Flags().BoolVar(&checkJSON, "json", false, "emit JSON")
	return checkCmd
}

// RunCheck lints the workspace and writes the outcome to out. It discovers the
// managed projects, builds the dependency graph tolerating cycles, and reports
// every dependency cycle and every dependency-constraint violation, as JSON when
// asJSON is set. A non-empty set of problems is returned as an error so the
// command exits non-zero.
func RunCheck(logger *slog.Logger, fsys fs.FS, out io.Writer, asJSON bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	rules, err := project.ReadDependencyConstraints(fsys)
	if err != nil {
		return err
	}
	projects, err := managedProjects(fsys, false)
	if err != nil {
		return err
	}
	g, err := graph.BuildAllowingCycles(projects)
	if err != nil {
		return err
	}
	cycles := g.DetectCycles()
	violations := constraints.Check(projects, g, rules)

	logger.Info("checked workspace",
		"projects", len(projects), "rules", len(rules),
		"cycles", len(cycles), "violations", len(violations),
		"durationMs", time.Since(start).Milliseconds())

	if asJSON {
		return writeCheckJSON(out, cycles, violations)
	}
	return writeCheckText(out, cycles, violations, len(projects), len(rules))
}

// writeCheckText renders the lint outcome as plain text and returns an error
// when any cycle or violation was found.
func writeCheckText(out io.Writer, cycles [][]string, violations []constraints.Violation, projectCount, ruleCount int) error {
	if len(cycles) == 0 && len(violations) == 0 {
		_, err := fmt.Fprintf(out, "no cycles or constraint violations: %d rule(s), %d project(s)\n", ruleCount, projectCount)
		return err
	}
	for _, cycle := range cycles {
		if _, err := fmt.Fprintf(out, "dependency cycle: %s\n", strings.Join(cycle, " -> ")); err != nil {
			return err
		}
	}
	for _, violation := range violations {
		if _, err := fmt.Fprintf(out, "constraint violation: %s depends on %s, which %s\n",
			violation.Source, violation.Target, violation.Reason); err != nil {
			return err
		}
	}
	return checkProblemsError(cycles, violations)
}

// violationView is the JSON shape of a single constraint violation.
type violationView struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Reason string `json:"reason"`
}

// checkView is the JSON shape of the whole lint outcome.
type checkView struct {
	Cycles     [][]string      `json:"cycles"`
	Violations []violationView `json:"violations"`
}

// writeCheckJSON renders the lint outcome as JSON and returns an error when any
// cycle or violation was found, so the command still exits non-zero.
func writeCheckJSON(out io.Writer, cycles [][]string, violations []constraints.Violation) error {
	view := checkView{Cycles: cycles, Violations: []violationView{}}
	if view.Cycles == nil {
		view.Cycles = [][]string{}
	}
	for _, violation := range violations {
		view.Violations = append(view.Violations, violationView(violation))
	}

	encoded, err := json.MarshalIndent(view, "", "  ")
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out, string(encoded)); err != nil {
		return err
	}
	return checkProblemsError(cycles, violations)
}

// checkProblemsError returns a non-nil error naming the problem counts when any
// cycle or violation was found, and nil otherwise.
func checkProblemsError(cycles [][]string, violations []constraints.Violation) error {
	if len(cycles) == 0 && len(violations) == 0 {
		return nil
	}
	return fmt.Errorf("%d cycle(s), %d constraint violation(s)", len(cycles), len(violations))
}
