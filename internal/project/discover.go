package project

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"strings"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

// configFile is the optional per-project config file name.
const configFile = "utilitas.yaml"

// Discover walks the workspace and returns the projects it finds.
func Discover(fsys fs.FS) ([]Project, error) {
	projects := []Project{}

	err := fs.WalkDir(fsys, ".", func(dirPath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() {
			return nil
		}

		proj, ok, err := detectDir(fsys, dirPath)
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}

		projects = append(projects, proj)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return projects, nil
}

// detectDir builds the project rooted at dirPath, merging its optional config,
// or reports that the directory is not a project.
func detectDir(fsys fs.FS, dirPath string) (Project, bool, error) {
	base, found, err := detectManifest(fsys, dirPath)
	if err != nil {
		return Project{}, false, err
	}
	if !found {
		return Project{}, false, nil
	}

	cfg, err := readConfig(fsys, dirPath)
	if err != nil {
		return Project{}, false, err
	}
	return cfg.applyTo(base), true, nil
}

// manifestKind maps a manifest file to its language and a name parser.
type manifestKind struct {
	filename  string
	language  Language
	parseName func(content []byte) (string, bool, error)
}

// manifestKinds lists manifests in precedence order: the first present in a
// directory determines the project's language.
var manifestKinds = []manifestKind{
	{"go.mod", Go, parseGoModuleName},
	{"package.json", Node, parsePackageJSONName},
	{"pyproject.toml", Python, parsePyprojectName},
}

// detectManifest finds the first recognized manifest in dirPath and builds a base project from it.
func detectManifest(fsys fs.FS, dirPath string) (Project, bool, error) {
	for _, kind := range manifestKinds {
		content, err := fs.ReadFile(fsys, path.Join(dirPath, kind.filename))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return Project{}, false, err
		}
		name, ok, err := kind.parseName(content)
		if err != nil {
			return Project{}, false, err
		}
		if !ok {
			continue
		}
		return Project{Name: name, Language: kind.language, Root: dirPath}, true, nil
	}
	return Project{}, false, nil
}

// config is the optional per-project utilitas.yaml.
type config struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
}

// applyTo merges the config onto a base project: a non-empty name overrides, other fields are added.
func (c config) applyTo(base Project) Project {
	if c.Name != "" {
		base.Name = c.Name
	}
	base.Version = c.Version
	return base
}

// readConfig reads the optional utilitas.yaml in dirPath; an absent file yields a zero config.
func readConfig(fsys fs.FS, dirPath string) (config, error) {
	content, err := fs.ReadFile(fsys, path.Join(dirPath, configFile))
	if errors.Is(err, fs.ErrNotExist) {
		return config{}, nil
	}
	if err != nil {
		return config{}, err
	}
	var cfg config
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return config{}, err
	}
	return cfg, nil
}

// parseGoModuleName returns the module path from go.mod content.
func parseGoModuleName(content []byte) (string, bool, error) {
	for line := range strings.SplitSeq(string(content), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "module ") {
			continue
		}
		return strings.TrimSpace(strings.TrimPrefix(line, "module")), true, nil
	}
	return "", false, nil
}

// parsePackageJSONName returns the name field from package.json content.
func parsePackageJSONName(content []byte) (string, bool, error) {
	var manifest struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(content, &manifest); err != nil {
		return "", false, err
	}
	return manifest.Name, manifest.Name != "", nil
}

// parsePyprojectName returns the [project] name from pyproject.toml content.
func parsePyprojectName(content []byte) (string, bool, error) {
	var manifest struct {
		Project struct {
			Name string `toml:"name"`
		} `toml:"project"`
	}
	if err := toml.Unmarshal(content, &manifest); err != nil {
		return "", false, err
	}
	name := manifest.Project.Name
	return name, name != "", nil
}
