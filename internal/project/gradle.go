package project

import (
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
)

// gradleEcosystem discovers Gradle projects from build.gradle and
// build.gradle.kts. A Gradle module records no name of its own, so its identity
// comes from the directory, overridden by the Gradle project path declared in a
// governing settings file (see gradleScope). It is scoped because that settings
// file is an ancestor of the modules it names.
type gradleEcosystem struct{}

func (gradleEcosystem) manifests() []string {
	return []string{"build.gradle", "build.gradle.kts"}
}

func (gradleEcosystem) language() Language { return Gradle }

// parse reads a Gradle build file. Any build file present marks the directory as a
// project. Dependencies are the in-repo project(...) references; external
// group:artifact:version coordinates are not extracted, since inferred
// dependencies pointing outside the workspace are dropped anyway.
func (gradleEcosystem) parse(content []byte) (manifestInfo, bool, error) {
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

// identity resolves a Gradle module's identity from the governing settings scope,
// falling back to the directory base name when no settings file includes it.
func (gradleEcosystem) identity(_ manifestInfo, dir string, s scope) string {
	if governing, ok := s.(*gradleScope); ok {
		if id := governing.identityFor(dir); id != "" {
			return id
		}
	}
	return path.Base(dir)
}

// enter establishes the gradle scope for a directory's subtree when it declares a
// settings file, replacing any inherited scope because a settings file starts a
// new Gradle build. A directory without one keeps the inherited scope.
func (gradleEcosystem) enter(fsys fs.FS, dir string, names map[string]bool, parent scope) (scope, error) {
	filename, ok := gradleSettingsFile(names)
	if !ok {
		return parent, nil
	}
	content, err := fs.ReadFile(fsys, path.Join(dir, filename))
	if err != nil {
		return parent, err
	}
	return newGradleScope(dir, content), nil
}

// gradleProjectRef matches a Gradle project(...) dependency in both the Groovy
// form project(':lib') and the Kotlin form project(":lib"). The capture group is
// the project path with its leading colon removed, so :libs:util becomes
// libs:util.
var gradleProjectRef = regexp.MustCompile(`project\(\s*["']:?([^"']+)["']\s*\)`)

// gradleScope carries the module identities declared by a settings file,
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
// the empty string when no settings file includes it.
func (s *gradleScope) identityFor(dirPath string) string {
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
func newGradleScope(root string, content []byte) *gradleScope {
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
	return &gradleScope{identity: identity}
}
