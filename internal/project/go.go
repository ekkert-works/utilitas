package project

import "golang.org/x/mod/modfile"

// goEcosystem discovers Go modules from go.mod.
type goEcosystem struct{ contentIdentity }

func (goEcosystem) manifests() []string { return []string{"go.mod"} }

func (goEcosystem) language() Language { return Go }

// parse extracts the module path and required module paths from go.mod content.
func (goEcosystem) parse(content []byte) (manifestInfo, bool, error) {
	parsed, err := modfile.Parse("go.mod", content, nil)
	if err != nil {
		return manifestInfo{}, false, err
	}
	if parsed.Module == nil {
		return manifestInfo{}, false, nil
	}

	var deps []string
	for _, req := range parsed.Require {
		deps = append(deps, req.Mod.Path)
	}
	return manifestInfo{name: parsed.Module.Mod.Path, deps: deps}, true, nil
}
