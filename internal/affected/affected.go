// Package affected computes which projects a set of changes touches.
package affected

import (
	"path"
	"strings"

	"github.com/ekkert/utilitas/internal/project"
)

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

// encloses reports whether root is the file itself or an ancestor directory of it.
func encloses(root, file string) bool {
	if root == "." {
		return true
	}
	return file == root || strings.HasPrefix(file, root+"/")
}
