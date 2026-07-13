// Package bootstrap plans the files that scaffold a new Go monorepo and its
// applications in a hexagonal layout.
package bootstrap

import (
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// Action is one planned file write. A pending action needs Content written to
// Path; a skipped action records that the target already exists.
type Action struct {
	Description string
	Path        string
	Content     string
	Pending     bool
}

const gitignoreContent = ".utilitas/\n"

const rootConfigContent = `# utilitas workspace configuration.

# Files that affect every project; a change to one marks all projects affected.
# global_dependencies:
#   - go.work

# Bounds for the task cache.
# cache:
#   max_size: 1GB
#   ttl: 168h
`

// PlanRepo computes the root scaffold for a new monorepo named name: the
// workspace files under name/, with goVersion written into go.work.
func PlanRepo(fsys fs.FS, name, goVersion string) ([]Action, error) {
	if name == "" || strings.Contains(name, "/") {
		return nil, fmt.Errorf("invalid repo name %q: must be a single path segment", name)
	}
	return []Action{
		fileAction(fsys, path.Join(name, "go.work"), "go workspace", "go "+goVersion+"\n"),
		fileAction(fsys, path.Join(name, "utilitas.yaml"), "workspace config", rootConfigContent),
		fileAction(fsys, path.Join(name, ".gitignore"), "ignore the cache directory", gitignoreContent),
		fileAction(fsys, path.Join(name, "README.md"), "readme", readmeContent(name)),
	}, nil
}

// fileAction plans a file write, marking it pending only when the target is
// absent so an existing file is never overwritten.
func fileAction(fsys fs.FS, filePath, description, content string) Action {
	if _, err := fs.Stat(fsys, filePath); err == nil {
		return Action{Description: description + " (exists)", Path: filePath}
	}
	return Action{Description: description, Path: filePath, Content: content, Pending: true}
}

func readmeContent(name string) string {
	return "# " + name + `

A Go monorepo managed by utilitas.

## Add an application

    utilitas bootstrap app <name>

## Common commands

    utilitas list
    utilitas graph
    utilitas affected
    utilitas run test
`
}
