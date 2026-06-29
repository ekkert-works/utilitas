package project

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"sort"
	"strings"
	"unicode"

	"github.com/BurntSushi/toml"
	"golang.org/x/mod/modfile"
	"gopkg.in/yaml.v3"
)

// configFile is the optional per-project config file name.
const configFile = "utilitas.yaml"

// Discover walks the workspace and returns the projects it finds. Paths matched
// by a .gitignore are skipped, so directories like node_modules are not descended
// into. Each directory's .gitignore governs the subtree below it, with patterns
// matched relative to that directory.
func Discover(fsys fs.FS) ([]Project, error) {
	projects := []Project{}
	var scopes []ignoreScope

	err := fs.WalkDir(fsys, ".", func(dirPath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() {
			return nil
		}

		scopes = governing(scopes, dirPath)
		if dirPath != "." && ignoredBy(scopes, dirPath, true) {
			return fs.SkipDir
		}

		withChild, loadErr := withGitignore(scopes, fsys, dirPath)
		if loadErr != nil {
			return loadErr
		}
		scopes = withChild

		proj, ok, err := detectDir(fsys, dirPath)
		if err != nil {
			return err
		}
		if ok {
			projects = append(projects, proj)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return projects, nil
}

// governing keeps the scopes whose directory contains dirPath. Because the walk
// descends depth-first, this drops the scopes of sibling subtrees already left.
func governing(scopes []ignoreScope, dirPath string) []ignoreScope {
	var kept []ignoreScope
	for _, scope := range scopes {
		if scope.governs(dirPath) {
			kept = append(kept, scope)
		}
	}
	return kept
}

// ignoredBy reports whether the active scopes ignore the path. Scopes are
// ordered shallowest first, so a deeper .gitignore overrides a shallower one and
// a negation can re-include what a parent ignored.
func ignoredBy(scopes []ignoreScope, relPath string, isDir bool) bool {
	ignored := false
	for _, scope := range scopes {
		switch scope.verdictFor(relPath, isDir) {
		case verdictIgnore:
			ignored = true
		case verdictInclude:
			ignored = false
		}
	}
	return ignored
}

// withGitignore appends the .gitignore of dirPath, when present, as a new scope
// governing that directory's subtree.
func withGitignore(scopes []ignoreScope, fsys fs.FS, dirPath string) ([]ignoreScope, error) {
	content, err := fs.ReadFile(fsys, path.Join(dirPath, ".gitignore"))
	if errors.Is(err, fs.ErrNotExist) {
		return scopes, nil
	}
	if err != nil {
		return scopes, err
	}
	return append(scopes, ignoreScope{dir: dirPath, matcher: parseGitignore(content)}), nil
}

// WalkFiles calls fn for each file under root that no governing .gitignore
// excludes, in the deterministic lexical order of fs.WalkDir. A directory that
// is ignored is not descended into. The patterns come from the .gitignore files
// nested under root, matched relative to the directory that declares them.
func WalkFiles(fsys fs.FS, root string, fn func(filePath string) error) error {
	scopes, err := ancestorScopes(fsys, root)
	if err != nil {
		return err
	}
	return fs.WalkDir(fsys, root, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		isDir := entry.IsDir()
		if isDir && entry.Name() == ".git" {
			// Git ignores its own directory implicitly; it is never in .gitignore.
			return fs.SkipDir
		}

		scopes = governing(scopes, filePath)
		if filePath != root && ignoredBy(scopes, filePath, isDir) {
			if isDir {
				return fs.SkipDir
			}
			return nil
		}

		if !isDir {
			return fn(filePath)
		}

		withChild, loadErr := withGitignore(scopes, fsys, filePath)
		if loadErr != nil {
			return loadErr
		}
		scopes = withChild
		return nil
	})
}

// ancestorScopes loads the .gitignore files of root's ancestor directories, so a
// walk rooted at root honors the ignore rules declared above it, such as a
// workspace-root .gitignore that excludes node_modules everywhere.
func ancestorScopes(fsys fs.FS, root string) ([]ignoreScope, error) {
	var scopes []ignoreScope
	if root == "." {
		return scopes, nil
	}

	segments := strings.Split(root, "/")
	for i := range segments {
		dir := "."
		if i > 0 {
			dir = strings.Join(segments[:i], "/")
		}
		withAncestor, err := withGitignore(scopes, fsys, dir)
		if err != nil {
			return nil, err
		}
		scopes = withAncestor
	}
	return scopes, nil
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

	cfg, present, err := readConfig(fsys, dirPath)
	if err != nil {
		return Project{}, false, err
	}
	proj := cfg.applyTo(base)
	proj.Configured = present
	return proj, true, nil
}

// manifestInfo is what a manifest parser extracts: the project's ecosystem
// identity and the identities it requires within that ecosystem.
type manifestInfo struct {
	name string
	deps []string
}

// manifestKind maps a manifest file to its language and a parser.
type manifestKind struct {
	filename string
	language Language
	parse    func(content []byte) (manifestInfo, bool, error)
}

// manifestKinds lists manifests in precedence order: the first present in a
// directory determines the project's language.
var manifestKinds = []manifestKind{
	{"go.mod", Go, parseGoManifest},
	{"package.json", Node, parsePackageJSON},
	{"pyproject.toml", Python, parsePyproject},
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
		info, ok, err := kind.parse(content)
		if err != nil {
			return Project{}, false, err
		}
		if !ok {
			continue
		}
		return Project{
			Name:         info.name,
			Language:     kind.language,
			Root:         dirPath,
			ManifestName: info.name,
			ManifestDeps: info.deps,
		}, true, nil
	}
	return Project{}, false, nil
}

// config is the optional per-project utilitas.yaml.
type config struct {
	Name      string            `yaml:"name"`
	Version   string            `yaml:"version"`
	DependsOn []string          `yaml:"depends_on"`
	Tasks     map[string]string `yaml:"tasks"`
}

// applyTo merges the config onto a base project: a non-empty name overrides the
// display name, other fields are added. ManifestName is left untouched so
// dependency resolution still works after a rename.
func (c config) applyTo(base Project) Project {
	if c.Name != "" {
		base.Name = c.Name
	}
	base.Version = c.Version
	base.DependsOn = c.DependsOn
	base.Tasks = c.Tasks
	return base
}

// readConfig reads the optional utilitas.yaml in dirPath, reporting whether the
// file was present; an absent file yields a zero config and present=false.
func readConfig(fsys fs.FS, dirPath string) (config, bool, error) {
	content, err := fs.ReadFile(fsys, path.Join(dirPath, configFile))
	if errors.Is(err, fs.ErrNotExist) {
		return config{}, false, nil
	}
	if err != nil {
		return config{}, false, err
	}
	var cfg config
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return config{}, false, err
	}
	return cfg, true, nil
}

// parseGoManifest extracts the module path and required module paths from go.mod content.
func parseGoManifest(content []byte) (manifestInfo, bool, error) {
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

// parsePackageJSON extracts the name and dependency names from package.json content.
func parsePackageJSON(content []byte) (manifestInfo, bool, error) {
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

// parsePyproject extracts the [project] name and dependency distribution names from pyproject.toml.
func parsePyproject(content []byte) (manifestInfo, bool, error) {
	var manifest struct {
		Project struct {
			Name         string   `toml:"name"`
			Dependencies []string `toml:"dependencies"`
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
	return manifestInfo{name: name, deps: deps}, name != "", nil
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

// emptyToNil normalizes an empty slice to nil so projects without dependencies
// compare equal to a zero-valued slice.
func emptyToNil(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	return s
}
