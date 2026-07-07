// Package constraints enforces path-glob dependency boundary rules over the
// transitive dependency graph.
package constraints

import (
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// Violation is one broken rule: the Source project transitively reaches the
// Target project in a way the rule forbids, for the stated Reason.
type Violation struct {
	Source string
	Target string
	Reason string
}

// Check returns every dependency-constraint violation among the projects. For
// each rule, every project whose Root matches the rule's Source is checked
// against the projects it transitively depends on.
func Check(projects []project.Project, g *graph.Graph, rules []project.ConstraintRule) []Violation {
	return nil
}
