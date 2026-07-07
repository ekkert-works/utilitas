// Package constraints enforces path-glob dependency boundary rules over the
// transitive dependency graph.
package constraints

import (
	"fmt"

	"github.com/ekkert/utilitas/internal/glob"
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
	rootByName := make(map[string]string, len(projects))
	for _, p := range projects {
		rootByName[p.Name] = p.Root
	}

	var violations []Violation
	for _, rule := range rules {
		for _, source := range projects {
			if !glob.Match(rule.Source, source.Root) {
				continue
			}
			for _, target := range g.DependencyClosure([]string{source.Name}) {
				if target == source.Name {
					continue
				}
				if reason, forbidden := ruleForbids(rule, rootByName[target]); forbidden {
					violations = append(violations, Violation{
						Source: source.Name,
						Target: target,
						Reason: reason,
					})
				}
			}
		}
	}
	return violations
}

// ruleForbids reports whether a rule forbids depending on a target with the
// given root, and why. A target matching a denied glob is a violation; so is a
// target matching none of a non-empty allow-list.
func ruleForbids(rule project.ConstraintRule, targetRoot string) (string, bool) {
	if pattern, matched := matchAny(rule.Deny, targetRoot); matched {
		return fmt.Sprintf("matches denied pattern %q", pattern), true
	}
	if len(rule.Allow) > 0 {
		if _, matched := matchAny(rule.Allow, targetRoot); !matched {
			return fmt.Sprintf("outside allowed patterns %v", rule.Allow), true
		}
	}
	return "", false
}

// matchAny returns the first pattern that matches the path, if any.
func matchAny(patterns []string, filePath string) (string, bool) {
	for _, pattern := range patterns {
		if glob.Match(pattern, filePath) {
			return pattern, true
		}
	}
	return "", false
}
