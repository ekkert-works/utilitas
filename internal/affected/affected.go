// Package affected computes which projects a set of changes touches.
package affected

import (
	"path"

	"github.com/ekkert/utilitas/internal/glob"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// Affected returns the names of all projects a change reaches: those that own a
// changed file, plus every project that transitively depends on one of them.
func Affected(projects []project.Project, g *graph.Graph, changedFiles, globalDependencies []string) []string {
	if changedFilesMatchGlobalDependency(changedFiles, globalDependencies) {
		return allNames(projects)
	}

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

// changedFilesMatchGlobalDependency reports whether any changed file matches any
// of the global-dependency globs. A match means the change touched a file shared
// across the workspace, so every project is affected.
func changedFilesMatchGlobalDependency(changedFiles, globalDependencies []string) bool {
	for _, file := range changedFiles {
		for _, pattern := range globalDependencies {
			if glob.Match(pattern, file) {
				return true
			}
		}
	}
	return false
}

// allNames returns every project's name in discovery order.
func allNames(projects []project.Project) []string {
	names := make([]string, len(projects))
	for i, p := range projects {
		names[i] = p.Name
	}
	return names
}

// OwnerIndex resolves a file to its owning project by directory, so a lookup
// walks the file's parent directories rather than scanning every project. Build
// it once with NewOwnerIndex to resolve many files.
type OwnerIndex struct {
	// byRoot maps a project's cleaned root to the project. Roots are directories
	// with a manifest, so each is unique; nesting is resolved by walking upward.
	byRoot map[string]project.Project
	// root is the project rooted at ".", which encloses every file, if present.
	root    project.Project
	hasRoot bool
}

// NewOwnerIndex builds an owner index over the projects.
func NewOwnerIndex(projects []project.Project) OwnerIndex {
	index := OwnerIndex{byRoot: make(map[string]project.Project, len(projects))}
	for _, p := range projects {
		root := path.Clean(p.Root)
		if root == "." {
			index.root = p
			index.hasRoot = true
			continue
		}
		index.byRoot[root] = p
	}
	return index
}

// Owner returns the project whose root most nearly encloses the file. When
// projects are nested, the deepest enclosing project wins, found by walking the
// file's directories from the file upward to the first that is a project root.
func (index OwnerIndex) Owner(file string) (project.Project, bool) {
	for dir := path.Clean(file); ; dir = path.Dir(dir) {
		if p, ok := index.byRoot[dir]; ok {
			return p, true
		}
		if dir == "." {
			break
		}
	}
	return index.root, index.hasRoot
}

// OwningProject returns the project whose root most nearly encloses the file.
// When projects are nested, the deepest enclosing project wins. To resolve many
// files, build an OwnerIndex once and call Owner instead.
func OwningProject(projects []project.Project, file string) (project.Project, bool) {
	return NewOwnerIndex(projects).Owner(file)
}

// DirectlyAffected returns the names of projects that own at least one of the
// changed files, in discovery order.
func DirectlyAffected(projects []project.Project, changedFiles []string) []string {
	index := NewOwnerIndex(projects)
	hit := make(map[string]bool)
	for _, file := range changedFiles {
		if owner, ok := index.Owner(file); ok {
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
