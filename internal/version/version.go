// Package version computes project versions from conventional commits.
package version

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// breakingChangeFooter matches a conventional-commit breaking-change footer: the
// token in uppercase at the start of a body line, per the spec, capturing the
// note that follows it to the end of the body.
var breakingChangeFooter = regexp.MustCompile(`(?ms)^BREAKING[ -]CHANGE:[ \t]*(.*)`)

// breakingChangeNote returns the text following a BREAKING CHANGE footer and
// reports whether the body carries one.
func breakingChangeNote(body string) (string, bool) {
	match := breakingChangeFooter.FindStringSubmatch(body)
	if match == nil {
		return "", false
	}
	return strings.TrimSpace(match[1]), true
}

// Bump is the size of a version increase. The zero value is None, and the
// constants are ordered so a larger bump compares greater.
type Bump int

const (
	None Bump = iota
	Patch
	Minor
	Major
)

// Increment applies a bump to a semver version of the form major.minor.patch,
// keeping an optional leading "v". A None bump returns the version unchanged.
func Increment(current string, bump Bump) (string, error) {
	prefix := ""
	body := current
	if strings.HasPrefix(body, "v") {
		prefix = "v"
		body = body[1:]
	}

	parts := strings.Split(body, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid semver %q", current)
	}
	major, minor, patch, err := parseTriple(parts)
	if err != nil {
		return "", fmt.Errorf("invalid semver %q: %w", current, err)
	}

	switch bump {
	case Major:
		major, minor, patch = major+1, 0, 0
	case Minor:
		minor, patch = minor+1, 0
	case Patch:
		patch++
	}
	return fmt.Sprintf("%s%d.%d.%d", prefix, major, minor, patch), nil
}

func parseTriple(parts []string) (int, int, int, error) {
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, 0, err
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, 0, err
	}
	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		return 0, 0, 0, err
	}
	return major, minor, patch, nil
}

// String names the bump level.
func (b Bump) String() string {
	switch b {
	case Major:
		return "major"
	case Minor:
		return "minor"
	case Patch:
		return "patch"
	default:
		return "none"
	}
}

// HighestBump returns the largest bump among the commit subjects.
func HighestBump(subjects []string) Bump {
	highest := None
	for _, subject := range subjects {
		if bump := ParseBump(subject, ""); bump > highest {
			highest = bump
		}
	}
	return highest
}

// ParseBump reads the bump level from a conventional commit: feat gives a minor
// bump, fix gives a patch, a "!" before the colon or a BREAKING CHANGE footer in
// the body gives a major, and anything else gives none.
func ParseBump(subject, body string) Bump {
	if isBreaking(subject, body) {
		return Major
	}

	prefix, _, found := strings.Cut(subject, ":")
	if !found {
		return None
	}

	prefix = strings.TrimSpace(prefix)
	if scope := strings.Index(prefix, "("); scope >= 0 {
		prefix = prefix[:scope]
	}

	switch strings.TrimSpace(prefix) {
	case "feat":
		return Minor
	case "fix":
		return Patch
	default:
		return None
	}
}

// isBreaking reports whether a commit signals a breaking change, either through
// the "!" shorthand in the subject or a BREAKING CHANGE footer in the body.
func isBreaking(subject, body string) bool {
	prefix, _, found := strings.Cut(subject, ":")
	if found && strings.HasSuffix(strings.TrimSpace(prefix), "!") {
		return true
	}
	return breakingChangeFooter.MatchString(body)
}
