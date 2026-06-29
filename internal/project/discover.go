package project

import (
	"encoding/json"
	"io/fs"
	"path"
	"strings"

	"github.com/BurntSushi/toml"
)

// Discover walks the workspace and returns the projects it finds.
func Discover(fsys fs.FS) ([]Project, error) {
	projects := []Project{}

	err := fs.WalkDir(fsys, ".", func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}

		detected, ok, err := detect(fsys, filePath, entry.Name())
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}

		projects = append(projects, detected)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return projects, nil
}

// manifestKind maps a manifest file to its language and a name parser.
type manifestKind struct {
	language  Language
	parseName func(content []byte) (string, bool, error)
}

var manifests = map[string]manifestKind{
	"go.mod":         {Go, parseGoModuleName},
	"package.json":   {Node, parsePackageJSONName},
	"pyproject.toml": {Python, parsePyprojectName},
}

// detect builds a project from a manifest file, or reports that the file is not a manifest.
func detect(fsys fs.FS, filePath, fileName string) (Project, bool, error) {
	kind, ok := manifests[fileName]
	if !ok {
		return Project{}, false, nil
	}

	content, err := fs.ReadFile(fsys, filePath)
	if err != nil {
		return Project{}, false, err
	}
	name, ok, err := kind.parseName(content)
	if err != nil {
		return Project{}, false, err
	}
	if !ok {
		return Project{}, false, nil
	}

	return Project{Name: name, Language: kind.language, Root: path.Dir(filePath)}, true, nil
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
