package git

import (
	"fmt"
	"strings"
)

// MostRecentTag returns the most recent tag reachable from HEAD, reporting
// whether one was found. A repository with no reachable tags yields ("", false,
// nil), which the release commands treat as an initial release over the full
// history. Any other failure is returned as an error.
func MostRecentTag(repoDir string) (string, bool, error) {
	out, err := run(repoDir, "describe", "--tags", "--abbrev=0")
	if err != nil {
		if noMatchingTag(err) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("git describe --tags --abbrev=0: %w", err)
	}
	return strings.TrimSpace(out), true, nil
}

// MostRecentProjectTag returns the most recent tag of the form <projectName>@*
// reachable from HEAD, reporting whether one was found. A project with no such
// tag yields ("", false, nil), which the release commands treat as an initial
// release over that project's full history. A more recent tag for a different
// project is not chosen.
func MostRecentProjectTag(repoDir, projectName string) (string, bool, error) {
	match := projectName + "@*"
	out, err := run(repoDir, "describe", "--tags", "--abbrev=0", "--match", match)
	if err != nil {
		if noMatchingTag(err) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("git describe --tags --abbrev=0 --match %s: %w", match, err)
	}
	return strings.TrimSpace(out), true, nil
}

// noMatchingTag reports whether a describe failure is the expected "no matching
// tag reachable" case rather than a real error. git phrases it as "No names
// found" with no tags at all, and "No tags can describe" when tags exist but
// none match the requested pattern.
func noMatchingTag(err error) bool {
	message := err.Error()
	return strings.Contains(message, "No names found") ||
		strings.Contains(message, "No tags can describe")
}
