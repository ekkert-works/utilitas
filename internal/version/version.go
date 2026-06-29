// Package version computes project versions from conventional commits.
package version

import "strings"

// Bump is the size of a version increase. The zero value is None, and the
// constants are ordered so a larger bump compares greater.
type Bump int

const (
	None Bump = iota
	Patch
	Minor
	Major
)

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
