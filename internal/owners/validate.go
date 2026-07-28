package owners

import (
	"regexp"
	"slices"
	"strings"
)

// ProblemKind classifies a CODEOWNERS problem.
type ProblemKind string

const (
	// InvalidOwner marks an owner token that is not a handle, team, or email.
	InvalidOwner ProblemKind = "invalid-owner"
	// UnsupportedPattern marks a pattern using a form CODEOWNERS excludes from
	// gitignore syntax, which makes the line invalid and so skipped.
	UnsupportedPattern ProblemKind = "unsupported-pattern"
	// Shadowed marks a rule that a later rule's pattern fully covers, so it can
	// never be the last match and is unreachable.
	Shadowed ProblemKind = "shadowed"
)

// Problem is a single issue found in a CODEOWNERS file.
type Problem struct {
	Line    int
	Kind    ProblemKind
	Pattern string
	Owner   string
}

// line is a parsed CODEOWNERS rule with its 1-based line number.
type line struct {
	number  int
	pattern string
	owners  []string
}

// handleOrTeam matches a GitHub user handle (@name) or team (@org/team).
var handleOrTeam = regexp.MustCompile(`^@[A-Za-z0-9][A-Za-z0-9-]*(/[A-Za-z0-9._-]+)?$`)

// email matches a local@domain.tld owner token.
var email = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// Validate reads CODEOWNERS content and reports every problem it finds. Line
// numbers are 1-based and count blank and comment lines.
func Validate(content string) []Problem {
	lines := parseLines(content)

	var problems []Problem
	for index, current := range lines {
		if unsupportedPattern(current.pattern) {
			problems = append(problems, Problem{Line: current.number, Kind: UnsupportedPattern, Pattern: current.pattern})
			continue
		}
		for _, owner := range current.owners {
			if !validOwner(owner) {
				problems = append(problems, Problem{Line: current.number, Kind: InvalidOwner, Pattern: current.pattern, Owner: owner})
			}
		}
		if shadowedBy(current.pattern, lines[index+1:]) {
			problems = append(problems, Problem{Line: current.number, Kind: Shadowed, Pattern: current.pattern})
		}
	}
	return problems
}

// parseLines returns the rules in content, one per non-blank, non-comment line,
// carrying the 1-based line number.
func parseLines(content string) []line {
	var lines []line
	for index, raw := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.Fields(trimmed)
		lines = append(lines, line{number: index + 1, pattern: fields[0], owners: fields[1:]})
	}
	return lines
}

func validOwner(token string) bool {
	return handleOrTeam.MatchString(token) || email.MatchString(token)
}

// shadowedBy reports whether any of the later rules has a pattern that covers
// pattern, making the rule with pattern unreachable under last-match-wins.
func shadowedBy(pattern string, later []line) bool {
	for _, other := range later {
		if covers(other.pattern, pattern) {
			return true
		}
	}
	return false
}

// coverageKind classifies the shape of the path set a pattern matches. Shadow
// detection reasons about three shapes and declines to reason about the rest.
type coverageKind int

const (
	// coverageUnknown is a pattern whose wildcards put its path set beyond what
	// coverage reasons about. It covers nothing and nothing covers it.
	coverageUnknown coverageKind = iota
	// coverageEverything is "*" or "**", which match every path.
	coverageEverything
	// coverageSuffix is "*.ext", which matches every path whose last segment
	// carries the extension, at any depth.
	coverageSuffix
	// coveragePrefix is a path of literal segments, matching that path and
	// everything below it.
	coveragePrefix
)

// coverage describes the paths a pattern matches, in the terms shadow detection
// compares. It is derived from splitPattern, so it agrees with what the resolver
// matches.
type coverage struct {
	kind coverageKind
	// suffix is the extension a coverageSuffix pattern matches, leading dot
	// included.
	suffix string
	// segments is a coveragePrefix pattern's path, split on "/".
	segments []string
	// anchored matches from the workspace root only; an unanchored prefix matches
	// its segments at any depth.
	anchored bool
	// dirOnly matches below the path but not the path itself.
	dirOnly bool
}

// covers reports whether every path matched by inner is also matched by outer.
// A pattern always covers itself, so an exact duplicate is the reflexive case.
func covers(outer, inner string) bool {
	if outer == inner {
		return true
	}

	outerCoverage, innerCoverage := classify(outer), classify(inner)
	switch outerCoverage.kind {
	case coverageEverything:
		return true
	case coverageSuffix:
		return innerCoverage.kind == coverageSuffix && strings.HasSuffix(innerCoverage.suffix, outerCoverage.suffix)
	case coveragePrefix:
		return innerCoverage.kind == coveragePrefix && prefixCovers(outerCoverage, innerCoverage)
	default:
		return false
	}
}

// classify describes the path set a pattern matches. A wildcard outside the "*",
// "**", and "*.ext" forms yields coverageUnknown, so an unrecognized pattern is
// never reported as shadowing another.
func classify(pattern string) coverage {
	if pattern == "*" || pattern == "**" {
		return coverage{kind: coverageEverything}
	}
	if suffix, ok := extensionSuffix(pattern); ok {
		return coverage{kind: coverageSuffix, suffix: suffix}
	}

	core, anchored, dirOnly := splitPattern(pattern)
	if strings.ContainsAny(core, "*?") {
		return coverage{kind: coverageUnknown}
	}
	return coverage{
		kind:     coveragePrefix,
		segments: strings.Split(core, "/"),
		anchored: anchored,
		dirOnly:  dirOnly,
	}
}

// extensionSuffix returns the extension a "*.ext" pattern matches, leading dot
// included. It reports false for any other form, including one that carries a
// slash or a second wildcard.
func extensionSuffix(pattern string) (string, bool) {
	if !strings.HasPrefix(pattern, "*.") || strings.ContainsAny(pattern[1:], "*?/") {
		return "", false
	}
	return pattern[1:], true
}

// prefixCovers reports whether every path inner matches lies inside outer.
// Outer's segments have to appear as a run in inner's: at the root when outer is
// anchored, at any depth otherwise, which is why an anchored pattern never covers
// an unanchored one. A run ending before inner's last segment puts every inner
// path below outer; a run ending at it does so only when outer also matches the
// directory itself.
func prefixCovers(outer, inner coverage) bool {
	if outer.anchored && !inner.anchored {
		return false
	}

	for start := 0; start+len(outer.segments) <= len(inner.segments); start++ {
		if outer.anchored && start > 0 {
			return false
		}
		if !slices.Equal(outer.segments, inner.segments[start:start+len(outer.segments)]) {
			continue
		}
		if start+len(outer.segments) < len(inner.segments) {
			return true
		}
		return !outer.dirOnly || inner.dirOnly
	}
	return false
}
