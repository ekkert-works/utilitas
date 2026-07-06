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
		// git reports the tagless case with this message on a non-zero exit; it
		// is the expected "no release yet" state, not a failure to surface.
		if strings.Contains(err.Error(), "No names found") {
			return "", false, nil
		}
		return "", false, fmt.Errorf("git describe --tags --abbrev=0: %w", err)
	}
	return strings.TrimSpace(out), true, nil
}
