package project

import (
	"errors"
	"io/fs"
	"maps"
	"path"
	"runtime"
	"strings"
	"sync"
)

// configFile is the optional per-project config file name.
const configFile = "utilitas.yaml"

// Discover walks the workspace and returns the projects it finds. Paths matched
// by a .gitignore are skipped, so directories like node_modules are not descended
// into. Each directory's .gitignore governs the subtree below it, with patterns
// matched relative to that directory.
func Discover(fsys fs.FS) ([]Project, error) {
	// Discovery is dominated by the syscall latency of reading each directory and
	// its manifest, so independent subtrees are walked concurrently to overlap
	// that latency. The limit is set above the CPU count because the work waits
	// on I/O rather than compute.
	slots := make(chan struct{}, max(runtime.NumCPU()*2, 1))
	projects, err := discoverDir(fsys, ".", nil, nil, slots)
	if err != nil {
		return nil, err
	}
	if projects == nil {
		return []Project{}, nil
	}
	return projects, nil
}

// discoverDir returns the projects in dir and its subtree, in the lexical
// depth-first order fs.WalkDir would visit. It reads each directory once and
// probes for a manifest, config, or .gitignore only when the directory's entries
// show one is present. Child subtrees are walked concurrently, bounded by slots,
// and their results are concatenated in child order, so concurrency changes the
// timing but not the result. scopes are the .gitignore scopes governing dir, and
// ecoScopes the per-ecosystem subtree scopes; both are copied on change, so
// sibling subtrees share nothing mutable.
func discoverDir(fsys fs.FS, dir string, scopes []ignoreScope, ecoScopes scopeSet, slots chan struct{}) ([]Project, error) {
	self, isProject, childScopes, childEcoScopes, entries, err := readDir(fsys, dir, scopes, ecoScopes, slots)
	if err != nil {
		return nil, err
	}

	childDirs := childDirsToWalk(entries, dir, childScopes)

	var projects []Project
	if isProject {
		projects = append(projects, self)
	}
	if len(childDirs) == 0 {
		return projects, nil
	}

	subtrees := make([][]Project, len(childDirs))
	errs := make([]error, len(childDirs))
	var wg sync.WaitGroup
	for i, child := range childDirs {
		wg.Go(func() {
			subtrees[i], errs[i] = discoverDir(fsys, child, childScopes, childEcoScopes, slots)
		})
	}
	wg.Wait()

	for i := range childDirs {
		if errs[i] != nil {
			return nil, errs[i]
		}
		projects = append(projects, subtrees[i]...)
	}
	return projects, nil
}

// readDir does one directory's I/O under a slot: it reads the entries, loads any
// .gitignore, establishes any ecosystem subtree scope, and detects the project
// rooted there. Holding a slot only for this I/O, and releasing it before the
// caller recurses, keeps the recursive fan-out from deadlocking on the bounded
// slots.
func readDir(fsys fs.FS, dir string, scopes []ignoreScope, ecoScopes scopeSet, slots chan struct{}) (Project, bool, []ignoreScope, scopeSet, []fs.DirEntry, error) {
	slots <- struct{}{}
	defer func() { <-slots }()

	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return Project{}, false, nil, nil, nil, err
	}
	names := entryNames(entries)

	childScopes, err := appendGitignore(scopes, fsys, dir, names)
	if err != nil {
		return Project{}, false, nil, nil, nil, err
	}

	childEcoScopes, err := enterEcosystems(ecoScopes, fsys, dir, names)
	if err != nil {
		return Project{}, false, nil, nil, nil, err
	}

	self, isProject, err := detectDir(fsys, dir, names, childEcoScopes)
	if err != nil {
		return Project{}, false, nil, nil, nil, err
	}
	return self, isProject, childScopes, childEcoScopes, entries, nil
}

// childDirsToWalk returns the subdirectories of dir to descend into, in entry
// order, excluding those a governing .gitignore skips.
func childDirsToWalk(entries []fs.DirEntry, dir string, scopes []ignoreScope) []string {
	var dirs []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		child := path.Join(dir, entry.Name())
		if ignoredBy(scopes, child, true) {
			continue
		}
		dirs = append(dirs, child)
	}
	return dirs
}

// entryNames is the set of names directly in a directory, so testing for a
// manifest, config, or .gitignore is a map lookup rather than an open syscall.
func entryNames(entries []fs.DirEntry) map[string]bool {
	names := make(map[string]bool, len(entries))
	for _, entry := range entries {
		names[entry.Name()] = true
	}
	return names
}

// appendGitignore adds dir's .gitignore as a new scope when the directory
// declares one. It returns a fresh slice so sibling subtrees, which recurse from
// the same parent scopes, never share backing storage.
func appendGitignore(scopes []ignoreScope, fsys fs.FS, dir string, names map[string]bool) ([]ignoreScope, error) {
	if !names[".gitignore"] {
		return scopes, nil
	}
	content, err := fs.ReadFile(fsys, path.Join(dir, ".gitignore"))
	if err != nil {
		return scopes, err
	}
	next := make([]ignoreScope, len(scopes), len(scopes)+1)
	copy(next, scopes)
	return append(next, newIgnoreScope(dir, parseGitignore(content))), nil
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
	return append(scopes, newIgnoreScope(dirPath, parseGitignore(content))), nil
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
// or reports that the directory is not a project. names is the set of files in
// dirPath, so an absent manifest or config costs no open.
func detectDir(fsys fs.FS, dirPath string, names map[string]bool, ecoScopes scopeSet) (Project, bool, error) {
	base, found, err := detectManifest(fsys, dirPath, names, ecoScopes)
	if err != nil {
		return Project{}, false, err
	}
	if !found {
		return Project{}, false, nil
	}

	cfg, present, err := readConfig(fsys, dirPath, names)
	if err != nil {
		return Project{}, false, err
	}
	proj := cfg.applyTo(base)
	proj.Configured = present
	return proj, true, nil
}

// manifestInfo is what an ecosystem's parser extracts from a manifest: the
// project's ecosystem identity and the identities it requires within that
// ecosystem.
type manifestInfo struct {
	name string
	deps []string
	// dynamicVersion is true when the manifest declares its version as dynamic, so
	// there is no static version field to read.
	dynamicVersion bool
}

// ecosystem is one language's discovery rules: the manifest files it recognizes,
// how it parses one into an identity and dependencies, and how it names the
// project. Discover drives the registered ecosystems and assembles a uniform
// []Project, so adding a language is a new ecosystem value rather than a change to
// the walk.
type ecosystem interface {
	// manifests are the manifest filenames this ecosystem recognizes, in
	// precedence order within the ecosystem.
	manifests() []string
	language() Language
	parse(content []byte) (manifestInfo, bool, error)
	// identity resolves the project identity from parsed info, its directory, and
	// the scope governing the directory (nil for an ecosystem without one).
	identity(info manifestInfo, dir string, s scope) string
}

// scoped is implemented by an ecosystem whose project identity is non-local:
// declared in an ancestor file rather than the module's own manifest. enter reads
// that file as the walk descends and returns the scope governing the subtree.
type scoped interface {
	enter(fsys fs.FS, dir string, names map[string]bool, parent scope) (scope, error)
}

// scope is an opaque, per-ecosystem subtree context. The walk carries it without
// interpreting it; only the ecosystem that produced it reads it back.
type scope any

// scopeSet holds the scope governing the current directory for each ecosystem
// that establishes one, keyed by language.
type scopeSet map[Language]scope

// with returns a copy of the set with a language's scope replaced, so a subtree
// carries its own scope without mutating a set shared with sibling subtrees.
func (s scopeSet) with(language Language, value scope) scopeSet {
	next := make(scopeSet, len(s)+1)
	maps.Copy(next, s)
	next[language] = value
	return next
}

// contentIdentity supplies the default identity for an ecosystem whose project
// name is recorded in the manifest content. An ecosystem whose name is non-local,
// such as Gradle, resolves identity itself instead of embedding this.
type contentIdentity struct{}

func (contentIdentity) identity(info manifestInfo, _ string, _ scope) string {
	return info.name
}

// ecosystems are the recognized languages in precedence order: the first with a
// manifest present in a directory determines the project's language.
var ecosystems = []ecosystem{
	goEcosystem{},
	nodeEcosystem{},
	pythonEcosystem{},
	mavenEcosystem{},
	gradleEcosystem{},
}

// enterEcosystems asks each scoped ecosystem to establish the scope governing
// dir's subtree, returning the updated set. A scope is replaced only when its
// ecosystem produces a new one, so a directory that changes nothing keeps the
// inherited set and allocates nothing.
func enterEcosystems(current scopeSet, fsys fs.FS, dir string, names map[string]bool) (scopeSet, error) {
	result := current
	for _, eco := range ecosystems {
		collector, ok := eco.(scoped)
		if !ok {
			continue
		}
		language := eco.language()
		updated, err := collector.enter(fsys, dir, names, current[language])
		if err != nil {
			return nil, err
		}
		if updated != current[language] {
			result = result.with(language, updated)
		}
	}
	return result, nil
}

// detectManifest finds the first recognized manifest in dirPath and builds a base
// project from it. It opens a manifest only when names shows it is present, and
// resolves identity through the owning ecosystem, passing the scope governing the
// directory.
func detectManifest(fsys fs.FS, dirPath string, names map[string]bool, ecoScopes scopeSet) (Project, bool, error) {
	for _, eco := range ecosystems {
		for _, filename := range eco.manifests() {
			if !names[filename] {
				continue
			}
			content, err := fs.ReadFile(fsys, path.Join(dirPath, filename))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return Project{}, false, err
			}
			info, ok, err := eco.parse(content)
			if err != nil {
				return Project{}, false, err
			}
			if !ok {
				continue
			}
			name := eco.identity(info, dirPath, ecoScopes[eco.language()])
			return Project{
				Name:           name,
				Language:       eco.language(),
				Root:           dirPath,
				ManifestName:   name,
				ManifestDeps:   info.deps,
				DynamicVersion: info.dynamicVersion,
			}, true, nil
		}
	}
	return Project{}, false, nil
}

// config is the decoded utilitas.yaml. Name, Version, DependsOn, and Tasks are
// per-project fields. GlobalDependencies is a workspace-level field honored only
// in the root file; it is part of this struct so the root file, which is the
// union of both schemas, decodes without rejecting a valid key.
type config struct {
	Name                  string            `yaml:"name"`
	Version               string            `yaml:"version"`
	DependsOn             []string          `yaml:"depends_on"`
	Tasks                 map[string]string `yaml:"tasks"`
	AlwaysRun             []string          `yaml:"always_run"`
	GlobalDependencies    []string          `yaml:"global_dependencies"`
	Versioning            string            `yaml:"versioning"`
	DependencyConstraints []ConstraintRule  `yaml:"dependency_constraints"`
	Cache                 cacheConfig       `yaml:"cache"`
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
	base.AlwaysRun = c.AlwaysRun
	return base
}

// readConfig reads the optional utilitas.yaml in dirPath, reporting whether the
// file was present; an absent file yields a zero config and present=false. It
// opens the config only when names shows it is present.
func readConfig(fsys fs.FS, dirPath string, names map[string]bool) (config, bool, error) {
	if !names[configFile] {
		return config{}, false, nil
	}
	filePath := path.Join(dirPath, configFile)
	content, err := fs.ReadFile(fsys, filePath)
	if errors.Is(err, fs.ErrNotExist) {
		return config{}, false, nil
	}
	if err != nil {
		return config{}, false, err
	}
	cfg, err := decodeConfig(filePath, content)
	if err != nil {
		return config{}, false, err
	}
	if err := validateConfig(filePath, dirPath, cfg); err != nil {
		return config{}, false, err
	}
	return cfg, true, nil
}
