package project

import (
	"errors"
	"io/fs"
)

// ReadGlobalDependencies returns the global-dependency globs declared at the top
// level of the root utilitas.yaml. A changed file matching any of these globs
// affects every project. An absent file or field yields nil without error. The
// file is decoded strictly, so an unknown key is a ConfigError.
func ReadGlobalDependencies(fsys fs.FS) ([]string, error) {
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
	return cfg.GlobalDependencies, nil
}
