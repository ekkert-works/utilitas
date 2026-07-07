package project

import (
	"errors"
	"fmt"
	"io/fs"
)

// VersioningMode selects how the release commands compute versions across the
// workspace. It is a workspace-level setting read from the root utilitas.yaml.
type VersioningMode string

const (
	// Independent versions each project on its own: its range runs from its own
	// last tag and its version bumps from its own commits. This is the default.
	Independent VersioningMode = "independent"
	// Lockstep versions the whole workspace together: one range from the most
	// recent tag drives a single shared version that every project is set to.
	Lockstep VersioningMode = "lockstep"
)

// ReadVersioningMode returns the versioning mode declared at the top level of the
// root utilitas.yaml. An absent file or field defaults to Independent. The file is
// decoded strictly, so an unknown key is a ConfigError.
func ReadVersioningMode(fsys fs.FS) (VersioningMode, error) {
	content, err := fs.ReadFile(fsys, configFile)
	if errors.Is(err, fs.ErrNotExist) {
		return Independent, nil
	}
	if err != nil {
		return Independent, err
	}
	cfg, err := decodeConfig(configFile, content)
	if err != nil {
		return Independent, err
	}
	if cfg.Versioning == "" {
		return Independent, nil
	}
	mode := VersioningMode(cfg.Versioning)
	if mode != Independent && mode != Lockstep {
		return Independent, &ConfigError{
			Path: configFile,
			Err:  fmt.Errorf("unknown versioning %q, want %q or %q", cfg.Versioning, Independent, Lockstep),
		}
	}
	return mode, nil
}
