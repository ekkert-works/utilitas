package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"time"

	"github.com/ekkert/utilitas/internal/constraints"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// RunCheck lints the workspace and writes the outcome to out. It discovers the
// managed projects, builds the dependency graph tolerating cycles, and reports
// every dependency cycle and every dependency-constraint violation. A non-empty
// set of problems is returned as an error so the command exits non-zero.
func RunCheck(logger *slog.Logger, fsys fs.FS, out io.Writer) error {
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

	return writeCheckText(out, cycles, violations, len(projects), len(rules))
}

// writeCheckText renders the lint outcome as plain text and returns an error
// when any cycle or violation was found.
func writeCheckText(out io.Writer, cycles [][]string, violations []constraints.Violation, projectCount, ruleCount int) error {
	if len(cycles) == 0 && len(violations) == 0 {
		_, err := fmt.Fprintf(out, "no constraint violations: %d rule(s), %d project(s)\n", ruleCount, projectCount)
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
	return fmt.Errorf("%d cycle(s), %d constraint violation(s)", len(cycles), len(violations))
}
