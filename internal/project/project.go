// Package project models the projects discovered in a workspace.
package project

import "slices"

// Language identifies the ecosystem a project belongs to.
type Language string

const (
	Go     Language = "go"
	Node   Language = "node"
	Python Language = "python"
	Maven  Language = "maven"
	Gradle Language = "gradle"
)

// Project is a single project discovered in the workspace.
type Project struct {
	Name     string
	Language Language
	// Root is the project's directory, relative to the workspace root.
	Root string
	// Version is the published version, set from the project's config.
	Version string
	// DynamicVersion is true when the native manifest declares its version as
	// dynamic, so there is no static version to read or rewrite. A Python project
	// with dynamic = ["version"] in pyproject.toml sets it; its version comes from a
	// git tag or a source file at build time.
	DynamicVersion bool
	// ManifestName is the identity other projects use to require this one within
	// its ecosystem (module path for Go, package name for Node, distribution name
	// for Python). It is independent of Name, which a config may override.
	ManifestName string
	// ManifestDeps are the ManifestNames this project requires, inferred from its
	// native manifest within the same ecosystem.
	ManifestDeps []string
	// DependsOn lists project Names this project explicitly depends on, from its
	// config. It can express edges no manifest can, such as cross-language ones.
	DependsOn []string
	// Tasks maps a task name to the command that runs it, from config. It
	// overrides the per-language default command for that task.
	Tasks map[string]string
	// AlwaysRun lists task names that bypass the cache for this project, from
	// config. Such a task runs every time and its result is never stored.
	AlwaysRun []string
	// Configured is true when the project declares a utilitas.yaml. It is the
	// opt-in signal: a configured-only run manages only these projects.
	Configured bool
}

// AlwaysRuns reports whether the named task bypasses the cache for this project,
// so it runs every time regardless of any cached result.
func (p Project) AlwaysRuns(task string) bool {
	return slices.Contains(p.AlwaysRun, task)
}

// OnlyConfigured returns the projects that declare a utilitas.yaml, the set a
// configured-only run manages.
func OnlyConfigured(projects []Project) []Project {
	configured := make([]Project, 0, len(projects))
	for _, p := range projects {
		if p.Configured {
			configured = append(configured, p)
		}
	}
	return configured
}
