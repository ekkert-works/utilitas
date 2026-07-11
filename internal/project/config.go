package project

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// ConfigError reports a problem in a utilitas.yaml file. It names the file so the
// user can find and fix the misconfiguration.
type ConfigError struct {
	Path string
	Err  error
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("%s: %v", e.Path, e.Err)
}

func (e *ConfigError) Unwrap() error {
	return e.Err
}

// decodeConfig strictly decodes a utilitas.yaml, rejecting any key the schema
// does not define so a misspelled field fails loudly instead of being ignored.
// path is carried into any ConfigError so the message points at the file.
func decodeConfig(path string, content []byte) (config, error) {
	var cfg config
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		if errors.Is(err, io.EOF) {
			return config{}, nil
		}
		return config{}, &ConfigError{Path: path, Err: cleanDecodeError(err)}
	}
	return cfg, nil
}

// validateConfig checks a decoded config for problems the decoder cannot catch.
// dir is the config's directory; global_dependencies is a workspace-level key, so
// it is only valid in the root file and rejected anywhere else.
func validateConfig(path, dir string, cfg config) error {
	if dir != "." && len(cfg.GlobalDependencies) > 0 {
		return &ConfigError{
			Path: path,
			Err:  errors.New("global_dependencies is only valid in the workspace-root utilitas.yaml"),
		}
	}
	if dir != "." && cfg.Versioning != "" {
		return &ConfigError{
			Path: path,
			Err:  errors.New("versioning is only valid in the workspace-root utilitas.yaml"),
		}
	}
	if dir != "." && len(cfg.DependencyConstraints) > 0 {
		return &ConfigError{
			Path: path,
			Err:  errors.New("dependency_constraints is only valid in the workspace-root utilitas.yaml"),
		}
	}
	if dir != "." && cfg.Cache != (cacheConfig{}) {
		return &ConfigError{
			Path: path,
			Err:  errors.New("cache is only valid in the workspace-root utilitas.yaml"),
		}
	}
	for _, dependency := range cfg.DependsOn {
		if strings.TrimSpace(dependency) == "" {
			return &ConfigError{Path: path, Err: errors.New("depends_on entry must not be empty")}
		}
	}
	return nil
}

// unknownFieldPattern matches the yaml decoder's message for a rejected key,
// whose "in type project.config" suffix would otherwise leak an internal type.
var unknownFieldPattern = regexp.MustCompile(`field (\S+) not found in type \S+`)

// cleanDecodeError rewrites the yaml decoder's strict-mode errors into messages
// that name the unknown field without exposing the internal Go type.
func cleanDecodeError(err error) error {
	var typeErr *yaml.TypeError
	if !errors.As(err, &typeErr) {
		return err
	}
	messages := make([]string, len(typeErr.Errors))
	for i, message := range typeErr.Errors {
		messages[i] = unknownFieldPattern.ReplaceAllString(message, `unknown field "$1"`)
	}
	return errors.New(strings.Join(messages, "; "))
}
