package project

import (
	"slices"
	"strings"
	"unicode"

	"github.com/BurntSushi/toml"
)

// pythonEcosystem discovers Python distributions from pyproject.toml.
type pythonEcosystem struct{ contentIdentity }

func (pythonEcosystem) manifests() []string { return []string{"pyproject.toml"} }

func (pythonEcosystem) language() Language { return Python }

// parse extracts the [project] name and dependency distribution names from pyproject.toml.
func (pythonEcosystem) parse(content []byte) (manifestInfo, bool, error) {
	var manifest struct {
		Project struct {
			Name         string   `toml:"name"`
			Dependencies []string `toml:"dependencies"`
			Dynamic      []string `toml:"dynamic"`
		} `toml:"project"`
	}
	if err := toml.Unmarshal(content, &manifest); err != nil {
		return manifestInfo{}, false, err
	}

	var deps []string
	for _, requirement := range manifest.Project.Dependencies {
		if name := distributionName(requirement); name != "" {
			deps = append(deps, name)
		}
	}
	name := manifest.Project.Name
	dynamicVersion := slices.Contains(manifest.Project.Dynamic, "version")
	return manifestInfo{name: name, deps: deps, dynamicVersion: dynamicVersion}, name != "", nil
}

// distributionName extracts the distribution name from a PEP 508 requirement
// string, dropping any version specifier, extras, or environment marker.
func distributionName(requirement string) string {
	requirement = strings.TrimSpace(requirement)
	end := strings.IndexFunc(requirement, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '-' || r == '_')
	})
	if end == -1 {
		return requirement
	}
	return requirement[:end]
}
