package project

// ConstraintRule is a dependency boundary rule declared in the root utilitas.yaml.
// Source, Allow, and Deny are path globs matched against a project's Root. A rule
// selects the projects whose Root matches Source and constrains what those
// projects may transitively depend on: Allow lists the only globs a dependency
// may match, Deny lists globs a dependency must not match.
type ConstraintRule struct {
	Source string   `yaml:"source"`
	Allow  []string `yaml:"allow"`
	Deny   []string `yaml:"deny"`
}
