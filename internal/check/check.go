// Package check lints the workspace for dependency cycles and constraint
// violations.
package check

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/constraints"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// CheckResult is the outcome of linting the workspace: every dependency cycle,
// every constraint violation, and the counts of projects and rules considered.
type CheckResult struct {
	Cycles     [][]string
	Violations []constraints.Violation
	Projects   int
	Rules      int
}

// Check lints the workspace. It discovers the managed projects, builds the
// dependency graph tolerating cycles, and reports every dependency cycle and
// every dependency-constraint violation.
func Check(fsys fs.FS) (CheckResult, error) {
	rules, err := project.ReadDependencyConstraints(fsys)
	if err != nil {
		return CheckResult{}, err
	}
	projects, err := project.Managed(fsys, false)
	if err != nil {
		return CheckResult{}, err
	}
	g, err := graph.BuildAllowingCycles(projects)
	if err != nil {
		return CheckResult{}, err
	}
	return CheckResult{
		Cycles:     g.DetectCycles(),
		Violations: constraints.Check(projects, g, rules),
		Projects:   len(projects),
		Rules:      len(rules),
	}, nil
}
