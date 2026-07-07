package project

import (
	"errors"
	"io/fs"
)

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

// ReadDependencyConstraints returns the dependency-constraint rules declared at
// the top level of the root utilitas.yaml. An absent file or key yields no rules.
// The file is decoded strictly, so an unknown key is a ConfigError.
func ReadDependencyConstraints(fsys fs.FS) ([]ConstraintRule, error) {
	content, err := fs.ReadFile(fsys, configFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cfg, err := decodeConfig(configFile, content)
	if err != nil {
		return nil, err
	}
	return cfg.DependencyConstraints, nil
}
