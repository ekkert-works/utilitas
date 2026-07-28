package owners

import (
	"regexp"
	"strings"
)

// ProblemKind classifies a CODEOWNERS problem.
type ProblemKind string

const (
	// Malformed marks a non-comment line that declares a pattern but no owner.
	Malformed ProblemKind = "malformed"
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
		if len(current.owners) == 0 {
			problems = append(problems, Problem{Line: current.number, Kind: Malformed, Pattern: current.pattern})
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

// covers reports whether every path matched by inner is also matched by outer,
// following the same pattern grammar as matches: "*", "*.ext", and a directory
// or anchored prefix.
func covers(outer, inner string) bool {
	if outer == "*" || outer == inner {
		return true
	}
	return prefixCovers(outer, inner) || suffixCovers(outer, inner)
}

// suffixCovers reports whether outer and inner are both "*.ext" patterns and
// every path ending in inner's suffix also ends in outer's.
func suffixCovers(outer, inner string) bool {
	outerSuffix, ok := suffixKey(outer)
	if !ok {
		return false
	}
	innerSuffix, ok := suffixKey(inner)
	if !ok {
		return false
	}
	return strings.HasSuffix(innerSuffix, outerSuffix)
}

// suffixKey returns the suffix a "*.ext" pattern matches, including the leading
// dot. It reports false for any other pattern form.
func suffixKey(pattern string) (string, bool) {
	if strings.HasPrefix(pattern, "*.") {
		return pattern[1:], true
	}
	return "", false
}

// prefixCovers reports whether outer and inner are both directory or anchored
// prefix patterns and outer's prefix contains inner's.
func prefixCovers(outer, inner string) bool {
	outerPrefix, ok := prefixKey(outer)
	if !ok {
		return false
	}
	innerPrefix, ok := prefixKey(inner)
	if !ok {
		return false
	}
	return innerPrefix == outerPrefix || strings.HasPrefix(innerPrefix, outerPrefix+"/")
}

// prefixKey returns the path a directory or anchored prefix pattern matches
// against, matching how matches normalizes it. It reports false for the "*" and
// "*.ext" forms, which are not prefix patterns.
func prefixKey(pattern string) (string, bool) {
	if pattern == "*" || strings.HasPrefix(pattern, "*.") {
		return "", false
	}
	if strings.HasSuffix(pattern, "/") {
		return strings.Trim(pattern, "/"), true
	}
	return strings.TrimPrefix(pattern, "/"), true
}
