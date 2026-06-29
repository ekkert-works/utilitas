// Package project models the projects discovered in a workspace.
package project

// Language identifies the ecosystem a project belongs to.
type Language string

const (
	Go     Language = "go"
	Node   Language = "node"
	Python Language = "python"
)

// Project is a single project discovered in the workspace.
type Project struct {
	Name     string
	Language Language
	// Root is the project's directory, relative to the workspace root.
	Root string
	// Version is the published version, set from the project's config.
	Version string
}
