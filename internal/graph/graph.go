// Package graph models the dependency graph between projects.
package graph

import "github.com/ekkert/utilitas/internal/project"

// Graph is a directed dependency graph over project names. An edge from A to B
// means A depends on B.
type Graph struct {
	nodes []string
	// edges maps a project name to the names it depends on, in discovery order.
	edges map[string][]string
}

// Build resolves the dependency edges between the given projects. Inferred
// manifest dependencies that point outside the workspace are dropped.
func Build(projects []project.Project) (*Graph, error) {
	byManifest := make(map[string]project.Project, len(projects))
	for _, p := range projects {
		byManifest[p.ManifestName] = p
	}

	g := &Graph{
		nodes: make([]string, 0, len(projects)),
		edges: make(map[string][]string, len(projects)),
	}
	for _, p := range projects {
		g.nodes = append(g.nodes, p.Name)
		g.edges[p.Name] = inRepoDeps(p, byManifest)
	}
	return g, nil
}

// inRepoDeps resolves a project's inferred manifest dependencies to the names of
// the in-repo projects they refer to.
func inRepoDeps(p project.Project, byManifest map[string]project.Project) []string {
	var deps []string
	for _, manifestName := range p.ManifestDeps {
		target, ok := byManifest[manifestName]
		if !ok {
			continue
		}
		deps = append(deps, target.Name)
	}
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
