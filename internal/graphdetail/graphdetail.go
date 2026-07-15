// Package graphdetail builds the workspace dependency graph and answers
// introspection queries about it.
package graphdetail

import (
	"fmt"
	"io/fs"
	"slices"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

// BuildGraph discovers the managed projects and builds their dependency graph. By
// default only opted-in projects are considered; includeAll considers every
// discovered project.
func BuildGraph(fsys fs.FS, includeAll bool) (*graph.Graph, error) {
	projects, err := project.Managed(fsys, includeAll)
	if err != nil {
		return nil, err
	}
	return graph.Build(projects)
}

// ProjectDetail is the introspection result for a single project: its facts, the
// commands that run its tasks, and its dependency relationships in both
// directions. Each transitive list is the full reachable set excluding the
// project itself, so it is a superset of the matching direct list. All lists are
// sorted.
type ProjectDetail struct {
	Name                   string
	Language               project.Language
	Root                   string
	Tasks                  map[string]string
	Dependencies           []string
	TransitiveDependencies []string
	Dependents             []string
	TransitiveDependents   []string
}

// ShowProject discovers the managed projects and returns the named project's
// facts and dependency relationships. It errors when no managed project has that
// name. By default only opted-in projects are considered; includeAll considers
// every discovered project.
func ShowProject(fsys fs.FS, name string, includeAll bool) (ProjectDetail, error) {
	projects, err := project.Managed(fsys, includeAll)
	if err != nil {
		return ProjectDetail{}, err
	}
	target, ok := findProject(projects, name)
	if !ok {
		return ProjectDetail{}, fmt.Errorf("unknown project %q", name)
	}
	g, err := graph.Build(projects)
	if err != nil {
		return ProjectDetail{}, err
	}
	return ProjectDetail{
		Name:                   target.Name,
		Language:               target.Language,
		Root:                   target.Root,
		Tasks:                  task.ResolvedCommands(target),
		Dependencies:           sortedNames(g.Dependencies(name)),
		TransitiveDependencies: sortedNames(withoutSelf(g.DependencyClosure([]string{name}), name)),
		Dependents:             sortedNames(g.Dependents(name)),
		TransitiveDependents:   sortedNames(withoutSelf(g.DependentsClosure([]string{name}), name)),
	}, nil
}

// DependencyPath is the introspection result for `why`: the shortest dependency
// path from one project to another. Path is nil when `from` does not depend on
// `to`; ReverseExists is then true when `to` depends on `from` instead.
type DependencyPath struct {
	From          string
	To            string
	Path          []string
	ReverseExists bool
}

// WhyPath returns the shortest dependency path from one managed project to
// another. When there is no such path it reports whether the reverse dependency
// holds. By default only opted-in projects are considered; includeAll considers
// every discovered project.
func WhyPath(fsys fs.FS, from, to string, includeAll bool) (DependencyPath, error) {
	projects, err := project.Managed(fsys, includeAll)
	if err != nil {
		return DependencyPath{}, err
	}
	for _, name := range []string{from, to} {
		if _, ok := findProject(projects, name); !ok {
			return DependencyPath{}, fmt.Errorf("unknown project %q", name)
		}
	}
	g, err := graph.Build(projects)
	if err != nil {
		return DependencyPath{}, err
	}
	result := DependencyPath{From: from, To: to, Path: g.Path(from, to)}
	if result.Path == nil {
		result.ReverseExists = g.Path(to, from) != nil
	}
	return result, nil
}

// sortedNames returns a sorted copy, so callers never see the graph's internal
// slices or discovery order.
func sortedNames(names []string) []string {
	out := slices.Clone(names)
	slices.Sort(out)
	return out
}

// withoutSelf drops the project's own name from a closure, leaving only the
// projects it reaches.
func withoutSelf(names []string, self string) []string {
	out := make([]string, 0, len(names))
	for _, name := range names {
		if name != self {
			out = append(out, name)
		}
	}
	return out
}

// findProject returns the project with the given name, or false when none has it.
func findProject(projects []project.Project, name string) (project.Project, bool) {
	for _, p := range projects {
		if p.Name == name {
			return p, true
		}
	}
	return project.Project{}, false
}
