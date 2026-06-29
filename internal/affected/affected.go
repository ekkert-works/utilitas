// Package affected computes which projects a set of changes touches.
package affected

import (
	"path"
	"strings"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// Affected returns the names of all projects a change reaches: those that own a
// changed file, plus every project that transitively depends on one of them.
func Affected(projects []project.Project, g *graph.Graph, changedFiles []string) []string {
	reached := make(map[string]bool)
	var queue []string
	for _, name := range DirectlyAffected(projects, changedFiles) {
		reached[name] = true
		queue = append(queue, name)
	}

	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		for _, dependent := range g.Dependents(name) {
			if reached[dependent] {
				continue
			}
			reached[dependent] = true
			queue = append(queue, dependent)
		}
	}
	return namesInOrder(projects, reached)
}

// OwningProject returns the project whose root most nearly encloses the file.
// When projects are nested, the deepest enclosing project wins.
func OwningProject(projects []project.Project, file string) (project.Project, bool) {
	file = path.Clean(file)

	var owner project.Project
	found := false
	deepest := -1
	for _, p := range projects {
		if !encloses(p.Root, file) {
			continue
		}
		if len(p.Root) > deepest {
			owner = p
			deepest = len(p.Root)
			found = true
		}
	}
	return owner, found
}

// DirectlyAffected returns the names of projects that own at least one of the
// changed files, in discovery order.
func DirectlyAffected(projects []project.Project, changedFiles []string) []string {
	hit := make(map[string]bool)
	for _, file := range changedFiles {
		if owner, ok := OwningProject(projects, file); ok {
			hit[owner.Name] = true
		}
	}
	return namesInOrder(projects, hit)
}

// namesInOrder returns the names of the projects in the set, in discovery order.
func namesInOrder(projects []project.Project, set map[string]bool) []string {
	var names []string
	for _, p := range projects {
		if set[p.Name] {
			names = append(names, p.Name)
		}
	}
	return names
}

// encloses reports whether root is the file itself or an ancestor directory of it.
func encloses(root, file string) bool {
	if root == "." {
		return true
	}
	return file == root || strings.HasPrefix(file, root+"/")
}
