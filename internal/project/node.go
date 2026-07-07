package project

import (
	"encoding/json"
	"sort"
)

// nodeEcosystem discovers Node packages from package.json.
type nodeEcosystem struct{ contentIdentity }

func (nodeEcosystem) manifests() []string { return []string{"package.json"} }

func (nodeEcosystem) language() Language { return Node }

// parse extracts the name and dependency names from package.json content.
func (nodeEcosystem) parse(content []byte) (manifestInfo, bool, error) {
	var manifest struct {
		Name         string            `json:"name"`
		Dependencies map[string]string `json:"dependencies"`
	}
	if err := json.Unmarshal(content, &manifest); err != nil {
		return manifestInfo{}, false, err
	}

	deps := make([]string, 0, len(manifest.Dependencies))
	for name := range manifest.Dependencies {
		deps = append(deps, name)
	}
	sort.Strings(deps)
	return manifestInfo{name: manifest.Name, deps: emptyToNil(deps)}, manifest.Name != "", nil
}

// emptyToNil normalizes an empty slice to nil so projects without dependencies
// compare equal to a zero-valued slice.
func emptyToNil(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	return s
}
