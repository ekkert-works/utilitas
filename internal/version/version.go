// Package version computes project versions from conventional commits.
package version

import (
	"fmt"
	"strconv"
	"strings"
)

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
		if bump := ParseBump(subject); bump > highest {
			highest = bump
		}
	}
	return highest
}

// ParseBump reads the bump level from a conventional commit subject: feat gives
// a minor bump, fix gives a patch, a "!" before the colon gives a major, and
// anything else gives none.
func ParseBump(subject string) Bump {
	prefix, _, found := strings.Cut(subject, ":")
	if !found {
		return None
	}

	prefix = strings.TrimSpace(prefix)
	if strings.HasSuffix(prefix, "!") {
		return Major
	}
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
