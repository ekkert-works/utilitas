// Package graph models the dependency graph between projects.
package graph

import (
	"fmt"
	"sort"

	"github.com/ekkert/utilitas/internal/project"
)

// Graph is a directed dependency graph over project names. An edge from A to B
// means A depends on B.
type Graph struct {
	nodes []string
	// edges maps a project name to the names it depends on, in discovery order.
	edges map[string][]string
}

// manifestKey identifies a project within its ecosystem. Inferred dependencies
// resolve only within the same language, so a Node package and a Python
// distribution that share a name do not link to each other.
type manifestKey struct {
	language project.Language
	name     string
}

// Build resolves the dependency edges between the given projects. Inferred
// manifest dependencies that point outside the workspace are dropped.
func Build(projects []project.Project) (*Graph, error) {
	byManifest := make(map[manifestKey]project.Project, len(projects))
	for _, p := range projects {
		byManifest[manifestKey{p.Language, p.ManifestName}] = p
	}

	knownNames := make(map[string]bool, len(projects))
	for _, p := range projects {
		knownNames[p.Name] = true
	}
	if err := validateDependsOn(projects, knownNames); err != nil {
		return nil, err
	}

	g := &Graph{
		nodes: make([]string, 0, len(projects)),
		edges: make(map[string][]string, len(projects)),
	}
	for _, p := range projects {
		g.nodes = append(g.nodes, p.Name)
		g.edges[p.Name] = resolveDeps(p, byManifest)
	}
	return g, nil
}

// validateDependsOn rejects explicit dependencies on projects that do not exist,
// which catches typos in a project's config.
func validateDependsOn(projects []project.Project, knownNames map[string]bool) error {
	for _, p := range projects {
		for _, name := range p.DependsOn {
			if !knownNames[name] {
				return fmt.Errorf("project %q depends_on unknown project %q", p.Name, name)
			}
		}
	}
	return nil
}

// resolveDeps merges a project's inferred manifest dependencies (resolved within
// its ecosystem) with its explicit depends_on into a deduplicated, sorted list
// of project names.
func resolveDeps(p project.Project, byManifest map[manifestKey]project.Project) []string {
	set := make(map[string]bool)
	for _, manifestName := range p.ManifestDeps {
		if target, ok := byManifest[manifestKey{p.Language, manifestName}]; ok {
			set[target.Name] = true
		}
	}
	for _, name := range p.DependsOn {
		set[name] = true
	}

	if len(set) == 0 {
		return nil
	}
	deps := make([]string, 0, len(set))
	for name := range set {
		deps = append(deps, name)
	}
	sort.Strings(deps)
	return deps
}

// Dependencies returns the names of the projects the named project depends on.
func (g *Graph) Dependencies(name string) []string {
	return g.edges[name]
}

// Nodes returns the project names in discovery order.
func (g *Graph) Nodes() []string {
	return g.nodes
}
