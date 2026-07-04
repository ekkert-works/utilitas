package project

import (
	"errors"
	"io/fs"

	"gopkg.in/yaml.v3"
)

// workspaceConfig is the workspace-level slice of the root utilitas.yaml, read
// separately from the per-project config so workspace settings stay out of the
// Project model.
type workspaceConfig struct {
	GlobalDependencies []string `yaml:"global_dependencies"`
}

// ReadGlobalDependencies returns the global-dependency globs declared at the top
// level of the root utilitas.yaml. A changed file matching any of these globs
// affects every project. An absent file or field yields nil without error.
func ReadGlobalDependencies(fsys fs.FS) ([]string, error) {
	content, err := fs.ReadFile(fsys, configFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg workspaceConfig
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return nil, err
	}
	return cfg.GlobalDependencies, nil
}
