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
	// unanchored pattern matches a run of path segments at any depth.
	anchored bool
	// dirOnly matches directories only (the line ended with a slash).
	dirOnly bool
	// prefix is set for a trailing "/**": the segments match a prefix of the
	// path and everything below it, but not the prefix directory itself.
	prefix bool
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

	anyDepth := strings.HasPrefix(body, "**/")
	anchored := !anyDepth && strings.Contains(body, "/")
	prefix := strings.HasSuffix(body, "/**")

	body = strings.TrimSuffix(body, "/**")
	body = strings.TrimPrefix(body, "/")
	body = strings.TrimPrefix(body, "**/")

	return pattern{
		segments: strings.Split(body, "/"),
		anchored: anchored,
		dirOnly:  dirOnly,
		prefix:   prefix,
	}, true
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
		return p.matchesFrom(pathSegments, 0)
	}
	for start := 0; start+len(p.segments) <= len(pathSegments); start++ {
		if p.matchesFrom(pathSegments, start) {
			return true
		}
	}
	return false
}

// matchesFrom reports whether the pattern's segments align with the path
// starting at start. Without a trailing "/**" the pattern must consume the rest
// of the path; with one it must leave at least one segment underneath.
func (p pattern) matchesFrom(pathSegments []string, start int) bool {
	end := start + len(p.segments)
	if end > len(pathSegments) {
		return false
	}
	if !segmentsMatch(p.segments, pathSegments[start:end]) {
		return false
	}
	if p.prefix {
		return end < len(pathSegments)
	}
	return end == len(pathSegments)
}

// ignoreScope pairs a .gitignore matcher with the directory it governs. Its
// patterns apply to paths under that directory, matched relative to it.
type ignoreScope struct {
	dir     string
	matcher gitignore
}

// governs reports whether the scope's directory contains the path.
func (s ignoreScope) governs(relPath string) bool {
	if s.dir == "." {
		return true
	}
	return relPath == s.dir || strings.HasPrefix(relPath, s.dir+"/")
}

// ignores reports whether the path is ignored by this scope, matched relative to
// the scope's directory.
func (s ignoreScope) ignores(relPath string, isDir bool) bool {
	if s.dir == "." {
		return s.matcher.ignores(relPath, isDir)
	}
	return s.matcher.ignores(strings.TrimPrefix(relPath, s.dir+"/"), isDir)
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
