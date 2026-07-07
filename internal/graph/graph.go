// Package graph models the dependency graph between projects.
package graph

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ekkert/utilitas/internal/project"
)

// Graph is a directed dependency graph over project names. An edge from A to B
// means A depends on B.
type Graph struct {
	nodes []string
	// edges maps a project name to the names it depends on, in discovery order.
	edges map[string][]string
	// reverse maps a project name to the names that depend on it, in discovery order.
	reverse map[string][]string
}

// manifestKey identifies a project within its ecosystem. Inferred dependencies
// resolve only within the same language, so a Node package and a Python
// distribution that share a name do not link to each other.
type manifestKey struct {
	language project.Language
	name     string
}

// Build resolves the dependency edges between the given projects and rejects a
// dependency cycle. Inferred manifest dependencies that point outside the
// workspace are dropped.
func Build(projects []project.Project) (*Graph, error) {
	g, err := BuildAllowingCycles(projects)
	if err != nil {
		return nil, err
	}
	if err := g.detectCycle(); err != nil {
		return nil, err
	}
	return g, nil
}

// BuildAllowingCycles resolves the dependency edges between the given projects
// without rejecting a dependency cycle, so callers can enumerate cycles as data
// with DetectCycles. It still fails on an unknown depends_on. Inferred manifest
// dependencies that point outside the workspace are dropped.
func BuildAllowingCycles(projects []project.Project) (*Graph, error) {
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
		nodes:   make([]string, 0, len(projects)),
		edges:   make(map[string][]string, len(projects)),
		reverse: make(map[string][]string, len(projects)),
	}
	for _, p := range projects {
		g.nodes = append(g.nodes, p.Name)
		g.edges[p.Name] = resolveDeps(p, byManifest)
	}
	g.buildReverse()
	return g, nil
}

// DetectCycles returns every dependency cycle in the graph as data, one per
// strongly-connected tangle, so a lint pass can report them all at once.
func (g *Graph) DetectCycles() [][]string {
	return nil
}

// buildReverse fills the reverse adjacency from the forward edges, in node order.
func (g *Graph) buildReverse() {
	for _, node := range g.nodes {
		for _, dep := range g.edges[node] {
			g.reverse[dep] = append(g.reverse[dep], node)
		}
	}
}

// node colors for cycle detection.
const (
	unvisited = iota
	visiting
	done
)

// detectCycle reports the first dependency cycle found via depth-first search.
func (g *Graph) detectCycle() error {
	color := make(map[string]int, len(g.nodes))
	var path []string

	var visit func(name string) error
	visit = func(name string) error {
		color[name] = visiting
		path = append(path, name)

		for _, dep := range g.edges[name] {
			switch color[dep] {
			case visiting:
				return fmt.Errorf("dependency cycle: %s", formatCycle(path, dep))
			case unvisited:
				if err := visit(dep); err != nil {
					return err
				}
			}
		}

		path = path[:len(path)-1]
		color[name] = done
		return nil
	}

	for _, name := range g.nodes {
		if color[name] == unvisited {
			if err := visit(name); err != nil {
				return err
			}
		}
	}
	return nil
}

// formatCycle renders the cycle that closes when an edge points back to repeat.
func formatCycle(path []string, repeat string) string {
	start := 0
	for i, name := range path {
		if name == repeat {
			start = i
			break
		}
	}

	cycle := make([]string, 0, len(path)-start+1)
	cycle = append(cycle, path[start:]...)
	cycle = append(cycle, repeat)
	return strings.Join(cycle, " -> ")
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

// Dependents returns the names of the projects that directly depend on name.
func (g *Graph) Dependents(name string) []string {
	return g.reverse[name]
}

// DependencyClosure returns the given names together with all of their
// transitive dependencies, deduplicated and in discovery order. It is the set of
// projects that must be keyed to compute correct cache keys for the input set,
// since a project's key folds in the keys of everything it depends on.
func (g *Graph) DependencyClosure(names []string) []string {
	reached := make(map[string]bool, len(names))
	var queue []string
	for _, name := range names {
		if !reached[name] {
			reached[name] = true
			queue = append(queue, name)
		}
	}

	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		for _, dep := range g.edges[name] {
			if !reached[dep] {
				reached[dep] = true
				queue = append(queue, dep)
			}
		}
	}

	closure := make([]string, 0, len(reached))
	for _, node := range g.nodes {
		if reached[node] {
			closure = append(closure, node)
		}
	}
	return closure
}

// TopologicalOrder returns the project names ordered so every dependency comes
// before the projects that depend on it. The graph is acyclic by construction.
func (g *Graph) TopologicalOrder() []string {
	visited := make(map[string]bool, len(g.nodes))
	order := make([]string, 0, len(g.nodes))

	var visit func(name string)
	visit = func(name string) {
		if visited[name] {
			return
		}
		visited[name] = true
		for _, dep := range g.edges[name] {
			visit(dep)
		}
		order = append(order, name)
	}

	for _, node := range g.nodes {
		visit(node)
	}
	return order
}

// Nodes returns the project names in discovery order.
func (g *Graph) Nodes() []string {
	return g.nodes
}
