package project

import (
	"path"
	"slices"
	"strings"
)

// gitignore decides whether a discovered path should be skipped, from the
// patterns in a .gitignore file. It covers the common case: a path component
// name, optionally with a trailing slash to mean directories only. It does not
// implement the full gitignore specification: anchored paths with embedded
// slashes, globs, negation, and nested .gitignore files are not honored.
type gitignore struct {
	// dirs match directories only (the pattern ended with a slash).
	dirs []string
	// names match a file or a directory.
	names []string
}

// parseGitignore reads the patterns from .gitignore content, skipping comments
// and blank lines.
func parseGitignore(content []byte) gitignore {
	var ignore gitignore
	for _, raw := range strings.Split(string(content), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		name := strings.Trim(line, "/")
		if strings.HasSuffix(line, "/") {
			ignore.dirs = append(ignore.dirs, name)
			continue
		}
		ignore.names = append(ignore.names, name)
	}
	return ignore
}

// ignores reports whether the path, relative to the workspace root, is ignored.
func (ignore gitignore) ignores(relPath string, isDir bool) bool {
	name := path.Base(relPath)
	if isDir && slices.Contains(ignore.dirs, name) {
		return true
	}
	return slices.Contains(ignore.names, name)
}
