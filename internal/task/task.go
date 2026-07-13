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
	project.Maven: {
		"build": "mvn -q -B compile",
		"test":  "mvn -q -B test",
	},
	project.Gradle: {
		"build": "gradle -q assemble",
		"test":  "gradle -q test",
	},
}

// DefaultCommands returns a copy of the built-in task commands for a language.
func DefaultCommands(language project.Language) map[string]string {
	out := make(map[string]string, len(defaultCommands[language]))
	maps.Copy(out, defaultCommands[language])
	return out
}

// ResolvedCommands returns every task defined for the project mapped to the
// command that runs it, with config overrides already applied. A project that
// declares its own tasks is taken at its word; one that declares none falls back
// to the language defaults, mirroring ResolveCommand.
func ResolvedCommands(p project.Project) map[string]string {
	if p.Tasks != nil {
		return maps.Clone(p.Tasks)
	}
	return DefaultCommands(p.Language)
}

// ResolveCommand returns the command that runs the named task for the project.
// A project that declares its own tasks is taken at its word: only those tasks
// are defined for it. A project with no tasks of its own falls back to the
// language defaults.
func ResolveCommand(p project.Project, taskName string) (string, bool) {
	// An explicit tasks map is the project's complete task set; the language
	// defaults apply only to a project that declares no tasks of its own.
	if p.Tasks != nil {
		command, ok := p.Tasks[taskName]
		return command, ok
	}
	if command, ok := defaultCommands[p.Language][taskName]; ok {
		return command, true
	}
	return "", false
}
