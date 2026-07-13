// Package bootstrap plans the files that scaffold a new Go monorepo and its
// applications in a hexagonal layout.
package bootstrap

import (
	"io/fs"
	"path"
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
	return []Action{
		{Description: "go workspace", Path: path.Join(name, "go.work"), Content: "go " + goVersion + "\n", Pending: true},
		{Description: "workspace config", Path: path.Join(name, "utilitas.yaml"), Content: rootConfigContent, Pending: true},
		{Description: "ignore the cache directory", Path: path.Join(name, ".gitignore"), Content: gitignoreContent, Pending: true},
		{Description: "readme", Path: path.Join(name, "README.md"), Content: readmeContent(name), Pending: true},
	}, nil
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
