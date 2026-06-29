// Package task resolves and orchestrates the tasks defined for projects.
package task

import (
	"maps"

	"github.com/ekkert/utilitas/internal/project"
)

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

// DefaultCommands returns a copy of the built-in task commands for a language.
func DefaultCommands(language project.Language) map[string]string {
	out := make(map[string]string, len(defaultCommands[language]))
	maps.Copy(out, defaultCommands[language])
	return out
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
