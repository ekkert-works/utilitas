// Package task resolves and orchestrates the tasks defined for projects.
package task

import "github.com/ekkert/utilitas/internal/project"

// defaultCommands holds the built-in command for each task, per language. A
// project's config can override any of these.
var defaultCommands = map[project.Language]map[string]string{
	project.Go: {
		"build": "go build ./...",
		"test":  "go test ./...",
	},
	project.Node: {
		"build": "npm run build",
		"test":  "npm test",
	},
	project.Python: {
		"build": "python -m build",
		"test":  "pytest",
	},
}

// ResolveCommand returns the command that runs the named task for the project.
// A command in the project's config takes precedence over the language default.
func ResolveCommand(p project.Project, taskName string) (string, bool) {
	if command, ok := p.Tasks[taskName]; ok {
		return command, true
	}
	if command, ok := defaultCommands[p.Language][taskName]; ok {
		return command, true
	}
	return "", false
}
