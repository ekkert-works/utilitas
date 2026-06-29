package project

import (
	"path"
	"strings"
)

// gitignore decides whether a discovered path should be skipped, from the
// patterns in a .gitignore file. It supports comments and blank lines, a
// trailing slash for directory-only patterns, leading-slash and embedded-slash
// anchoring to the workspace root, a leading "**/" for matching at any depth,
// and shell globs within a path segment. It does not implement negation ("!"),
// a trailing "/**", or nested .gitignore files.
type gitignore struct {
	patterns []pattern
}

// pattern is one parsed .gitignore line.
type pattern struct {
	// segments is the pattern split on "/", each segment a shell glob.
	segments []string
	// anchored matches against the whole path from the workspace root; an
	// unanchored pattern matches a trailing run of path segments at any depth.
	anchored bool
	// dirOnly matches directories only (the line ended with a slash).
	dirOnly bool
}

// parseGitignore reads the patterns from .gitignore content.
func parseGitignore(content []byte) gitignore {
	var ignore gitignore
	for _, line := range strings.Split(string(content), "\n") {
		if p, ok := parsePattern(line); ok {
			ignore.patterns = append(ignore.patterns, p)
		}
	}
	return ignore
}

// parsePattern parses one line, reporting ok=false for comments and blank lines.
func parsePattern(line string) (pattern, bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return pattern{}, false
	}

	dirOnly := strings.HasSuffix(line, "/")
	body := strings.TrimSuffix(line, "/")

	leadingSlash := strings.HasPrefix(body, "/")
	body = strings.TrimPrefix(body, "/")

	anyDepth := strings.HasPrefix(body, "**/")
	body = strings.TrimPrefix(body, "**/")

	anchored := leadingSlash || (!anyDepth && strings.Contains(body, "/"))
	return pattern{segments: strings.Split(body, "/"), anchored: anchored, dirOnly: dirOnly}, true
}

// ignores reports whether the path, relative to the workspace root, is ignored.
func (ignore gitignore) ignores(relPath string, isDir bool) bool {
	pathSegments := strings.Split(relPath, "/")
	for _, p := range ignore.patterns {
		if p.matches(pathSegments, isDir) {
			return true
		}
	}
	return false
}

func (p pattern) matches(pathSegments []string, isDir bool) bool {
	if p.dirOnly && !isDir {
		return false
	}
	if p.anchored {
		return segmentsMatch(p.segments, pathSegments)
	}
	if len(p.segments) > len(pathSegments) {
		return false
	}
	tail := pathSegments[len(pathSegments)-len(p.segments):]
	return segmentsMatch(p.segments, tail)
}

// segmentsMatch reports whether each pattern segment globs onto the path segment
// at the same position. A "*" matches within a segment but never across a slash.
func segmentsMatch(patternSegments, pathSegments []string) bool {
	if len(patternSegments) != len(pathSegments) {
		return false
	}
	for i, segment := range patternSegments {
		if ok, err := path.Match(segment, pathSegments[i]); err != nil || !ok {
			return false
		}
	}
	return true
}
