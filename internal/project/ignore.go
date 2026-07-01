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

// segment is one "/"-delimited part of a pattern, precompiled so a literal part
// is matched by comparison rather than re-parsed as a glob on every path.
type segment struct {
	text string
	// glob is true when text contains a shell-glob metacharacter and so must go
	// through path.Match; a literal segment is compared directly.
	glob bool
}

// pattern is one parsed .gitignore line.
type pattern struct {
	// segments is the pattern split on "/", each a precompiled segment.
	segments []segment
	// anchored matches against the whole path from the workspace root; an
	// unanchored pattern matches a run of path segments at any depth.
	anchored bool
	// dirOnly matches directories only (the line ended with a slash).
	dirOnly bool
	// prefix is set for a trailing "/**": the segments match a prefix of the
	// path and everything below it, but not the prefix directory itself.
	prefix bool
	// negate re-includes a path a previous pattern ignored (a leading "!").
	negate bool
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

	negate := strings.HasPrefix(line, "!")
	if negate {
		line = line[1:]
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
		segments: compileSegments(body),
		anchored: anchored,
		dirOnly:  dirOnly,
		prefix:   prefix,
		negate:   negate,
	}, true
}

// compileSegments splits a pattern body on "/" and marks which parts are globs,
// so matching a literal part costs a comparison instead of a path.Match parse.
func compileSegments(body string) []segment {
	parts := strings.Split(body, "/")
	segments := make([]segment, len(parts))
	for i, part := range parts {
		segments[i] = segment{text: part, glob: strings.ContainsAny(part, `*?[\`)}
	}
	return segments
}

// verdict is the decision of the last .gitignore pattern that matched a path.
type verdict int

const (
	verdictNone    verdict = iota // no pattern matched
	verdictIgnore                 // the last match was an ignore pattern
	verdictInclude                // the last match was a negation ("!") pattern
)

// verdictFor returns the decision of the last matching pattern. Order matters:
// a negation re-includes a path an earlier pattern ignored, and a later ignore
// pattern overrides an earlier negation.
func (ignore gitignore) verdictFor(relPath string, isDir bool) verdict {
	result := verdictNone
	pathSegments := strings.Split(relPath, "/")
	for _, p := range ignore.patterns {
		if !p.matches(pathSegments, isDir) {
			continue
		}
		if p.negate {
			result = verdictInclude
		} else {
			result = verdictIgnore
		}
	}
	return result
}

// ignores reports whether the path, relative to the workspace root, is ignored.
func (ignore gitignore) ignores(relPath string, isDir bool) bool {
	return ignore.verdictFor(relPath, isDir) == verdictIgnore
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
	prefix  string // dir + "/", precomputed so governs and verdictFor allocate nothing
	matcher gitignore
}

// newIgnoreScope builds a scope for the directory, precomputing its path prefix.
func newIgnoreScope(dir string, matcher gitignore) ignoreScope {
	return ignoreScope{dir: dir, prefix: dir + "/", matcher: matcher}
}

// governs reports whether the scope's directory contains the path.
func (s ignoreScope) governs(relPath string) bool {
	if s.dir == "." {
		return true
	}
	return relPath == s.dir || strings.HasPrefix(relPath, s.prefix)
}

// verdictFor returns this scope's decision for the path, matched relative to the
// scope's directory.
func (s ignoreScope) verdictFor(relPath string, isDir bool) verdict {
	if s.dir == "." {
		return s.matcher.verdictFor(relPath, isDir)
	}
	return s.matcher.verdictFor(strings.TrimPrefix(relPath, s.prefix), isDir)
}

// segmentsMatch reports whether each pattern segment matches the path segment at
// the same position. A literal segment is compared directly; only a glob segment
// is run through path.Match, which never matches across a slash.
func segmentsMatch(patternSegments []segment, pathSegments []string) bool {
	if len(patternSegments) != len(pathSegments) {
		return false
	}
	for i, seg := range patternSegments {
		if !seg.glob {
			if seg.text != pathSegments[i] {
				return false
			}
			continue
		}
		if ok, err := path.Match(seg.text, pathSegments[i]); err != nil || !ok {
			return false
		}
	}
	return true
}
