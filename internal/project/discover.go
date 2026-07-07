package project

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"io/fs"
	"path"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/BurntSushi/toml"
	"golang.org/x/mod/modfile"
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
	projects, err := discoverDir(fsys, ".", nil, gradleScope{}, slots)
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
// timing but not the result. scopes are the .gitignore scopes governing dir,
// shallowest first; appendGitignore returns a fresh slice, so sibling subtrees
// share nothing mutable.
func discoverDir(fsys fs.FS, dir string, scopes []ignoreScope, gs gradleScope, slots chan struct{}) ([]Project, error) {
	self, isProject, childScopes, childGradle, entries, err := readDir(fsys, dir, scopes, gs, slots)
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
			subtrees[i], errs[i] = discoverDir(fsys, child, childScopes, childGradle, slots)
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
// .gitignore, and detects the project rooted there. Holding a slot only for this
// I/O, and releasing it before the caller recurses, keeps the recursive fan-out
// from deadlocking on the bounded slots.
func readDir(fsys fs.FS, dir string, scopes []ignoreScope, gs gradleScope, slots chan struct{}) (Project, bool, []ignoreScope, gradleScope, []fs.DirEntry, error) {
	slots <- struct{}{}
	defer func() { <-slots }()

	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return Project{}, false, nil, gradleScope{}, nil, err
	}
	names := entryNames(entries)

	childScopes, err := appendGitignore(scopes, fsys, dir, names)
	if err != nil {
		return Project{}, false, nil, gradleScope{}, nil, err
	}

	childGradle, err := appendGradleSettings(gs, fsys, dir, names)
	if err != nil {
		return Project{}, false, nil, gradleScope{}, nil, err
	}

	self, isProject, err := detectDir(fsys, dir, names, childGradle)
	if err != nil {
		return Project{}, false, nil, gradleScope{}, nil, err
	}
	return self, isProject, childScopes, childGradle, entries, nil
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
func detectDir(fsys fs.FS, dirPath string, names map[string]bool, gs gradleScope) (Project, bool, error) {
	base, found, err := detectManifest(fsys, dirPath, names, gs)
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

// manifestInfo is what a manifest parser extracts: the project's ecosystem
// identity and the identities it requires within that ecosystem.
type manifestInfo struct {
	name string
	deps []string
}

// manifestKind maps a manifest file to its language and a parser. When
// nameFromDir is set, the project's identity comes from its directory rather than
// the manifest content, because the ecosystem (Gradle) does not record a module's
// own name in its build file.
type manifestKind struct {
	filename    string
	language    Language
	parse       func(content []byte) (manifestInfo, bool, error)
	nameFromDir bool
}

// manifestKinds lists manifests in precedence order: the first present in a
// directory determines the project's language.
var manifestKinds = []manifestKind{
	{filename: "go.mod", language: Go, parse: parseGoManifest},
	{filename: "package.json", language: Node, parse: parsePackageJSON},
	{filename: "pyproject.toml", language: Python, parse: parsePyproject},
	{filename: "pom.xml", language: Maven, parse: parseMaven},
	{filename: "build.gradle", language: Gradle, parse: parseGradle, nameFromDir: true},
	{filename: "build.gradle.kts", language: Gradle, parse: parseGradle, nameFromDir: true},
}

// detectManifest finds the first recognized manifest in dirPath and builds a
// base project from it. It opens a manifest only when names shows it is present.
func detectManifest(fsys fs.FS, dirPath string, names map[string]bool, gs gradleScope) (Project, bool, error) {
	for _, kind := range manifestKinds {
		if !names[kind.filename] {
			continue
		}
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
		name := info.name
		if kind.nameFromDir {
			name = gs.identityFor(dirPath)
			if name == "" {
				name = path.Base(dirPath)
			}
		}
		return Project{
			Name:         name,
			Language:     kind.language,
			Root:         dirPath,
			ManifestName: name,
			ManifestDeps: info.deps,
		}, true, nil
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
	GlobalDependencies    []string          `yaml:"global_dependencies"`
	Versioning            string            `yaml:"versioning"`
	DependencyConstraints []ConstraintRule  `yaml:"dependency_constraints"`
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

// parseMaven extracts the groupId:artifactId identity and dependencies from a
// Maven pom.xml. A module that omits its own groupId inherits it from its
// <parent>, the standard multi-module layout. Dependencies come from the direct
// <dependencies> block only, so a parent pom's <dependencyManagement> entries are
// not treated as edges.
func parseMaven(content []byte) (manifestInfo, bool, error) {
	var manifest struct {
		GroupID    string `xml:"groupId"`
		ArtifactID string `xml:"artifactId"`
		Parent     struct {
			GroupID string `xml:"groupId"`
		} `xml:"parent"`
		Dependencies []struct {
			GroupID    string `xml:"groupId"`
			ArtifactID string `xml:"artifactId"`
		} `xml:"dependencies>dependency"`
	}
	if err := xml.Unmarshal(content, &manifest); err != nil {
		return manifestInfo{}, false, err
	}
	if manifest.ArtifactID == "" {
		return manifestInfo{}, false, nil
	}
	groupID := manifest.GroupID
	if groupID == "" {
		groupID = manifest.Parent.GroupID
	}

	var deps []string
	for _, dep := range manifest.Dependencies {
		if dep.ArtifactID == "" {
			continue
		}
		deps = append(deps, dep.GroupID+":"+dep.ArtifactID)
	}
	return manifestInfo{name: groupID + ":" + manifest.ArtifactID, deps: deps}, true, nil
}

// gradleProjectRef matches a Gradle project(...) dependency in both the Groovy
// form project(':lib') and the Kotlin form project(":lib"). The capture group is
// the project path with its leading colon removed, so :libs:util becomes
// libs:util.
var gradleProjectRef = regexp.MustCompile(`project\(\s*["']:?([^"']+)["']\s*\)`)

// parseGradle reads a Gradle build file. A Gradle build file records no module
// name of its own, so identity comes from the directory (see manifestKind), and
// any build file present marks the directory as a project. Dependencies are the
// in-repo project(...) references; external group:artifact:version coordinates
// are not extracted, since inferred dependencies pointing outside the workspace
// are dropped anyway.
func parseGradle(content []byte) (manifestInfo, bool, error) {
	seen := make(map[string]bool)
	var deps []string
	for _, match := range gradleProjectRef.FindAllSubmatch(content, -1) {
		name := string(match[1])
		if seen[name] {
			continue
		}
		seen[name] = true
		deps = append(deps, name)
	}
	sort.Strings(deps)
	return manifestInfo{deps: deps}, true, nil
}

// gradleScope carries the module identities declared by a settings.gradle,
// governing the build root's subtree. Gradle records a module's name in the
// build's settings, not in the module's own build file, so a module's identity is
// resolved from the settings that include it.
type gradleScope struct {
	// identity maps a module directory, relative to the workspace root, to its
	// Gradle project identity (the include path with colons between segments, such
	// as libs:util).
	identity map[string]string
}

// identityFor returns the Gradle identity declared for the module directory, or
// the empty string when no settings.gradle includes it.
func (s gradleScope) identityFor(dirPath string) string {
	return s.identity[dirPath]
}

// gradleSettingsFile returns the settings file present in a directory, if any:
// settings.gradle (Groovy) or settings.gradle.kts (Kotlin).
func gradleSettingsFile(names map[string]bool) (string, bool) {
	for _, name := range []string{"settings.gradle", "settings.gradle.kts"} {
		if names[name] {
			return name, true
		}
	}
	return "", false
}

// appendGradleSettings establishes the gradle scope for a directory's subtree
// when it declares a settings file, replacing any inherited scope because a
// settings file starts a new Gradle build. A directory without one keeps the
// inherited scope.
func appendGradleSettings(current gradleScope, fsys fs.FS, dir string, names map[string]bool) (gradleScope, error) {
	filename, ok := gradleSettingsFile(names)
	if !ok {
		return current, nil
	}
	content, err := fs.ReadFile(fsys, path.Join(dir, filename))
	if err != nil {
		return current, err
	}
	return newGradleScope(dir, content), nil
}

// gradleIncludeLine captures the arguments of an include statement in a settings
// file. \b after include excludes includeBuild, which names a separate build.
var gradleIncludeLine = regexp.MustCompile(`(?m)^\s*include\b(.*)$`)

// gradleModulePath captures a colon-prefixed Gradle project path, such as
// :libs:util, dropping the leading colon.
var gradleModulePath = regexp.MustCompile(`["']:([^"']+)["']`)

// gradleRootName captures the rootProject.name assignment, which names the build
// root project itself.
var gradleRootName = regexp.MustCompile(`rootProject\.name\s*=\s*["']([^"']+)["']`)

// newGradleScope builds a gradle scope from a settings file at root. Each include
// path, such as :libs:util, names a module whose directory is the path segments
// joined under root and whose identity is those segments joined by colons.
// rootProject.name, when set, names the build root project itself.
func newGradleScope(root string, content []byte) gradleScope {
	identity := make(map[string]string)
	if match := gradleRootName.FindSubmatch(content); match != nil {
		identity[root] = string(match[1])
	}
	for _, include := range gradleIncludeLine.FindAllSubmatch(content, -1) {
		for _, ref := range gradleModulePath.FindAllSubmatch(include[1], -1) {
			modulePath := string(ref[1])
			segments := strings.Split(modulePath, ":")
			dir := path.Join(append([]string{root}, segments...)...)
			identity[dir] = modulePath
		}
	}
	return gradleScope{identity: identity}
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
