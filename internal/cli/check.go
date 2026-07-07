package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/constraints"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// RunCheck enforces the workspace's dependency-constraint rules and writes the
// outcome to out. It reads the rules from the root config, discovers the managed
// projects, builds the dependency graph, and reports every rule a project's
// transitive dependencies break. A non-empty set of violations is returned as an
// error so the command exits non-zero.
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
	g, err := graph.Build(projects)
	if err != nil {
		return err
	}
	violations := constraints.Check(projects, g, rules)

	logger.Info("checked dependency constraints",
		"projects", len(projects), "rules", len(rules), "violations", len(violations),
		"durationMs", time.Since(start).Milliseconds())

	if len(violations) == 0 {
		_, err = fmt.Fprintf(out, "no constraint violations: %d rule(s), %d project(s)\n", len(rules), len(projects))
		return err
	}
	for _, violation := range violations {
		if _, err := fmt.Fprintf(out, "constraint violation: %s depends on %s, which %s\n",
			violation.Source, violation.Target, violation.Reason); err != nil {
			return err
		}
	}
	return fmt.Errorf("%d constraint violation(s)", len(violations))
}
