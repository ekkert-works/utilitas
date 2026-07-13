package git

import (
	"fmt"
	"strings"
)

// RemoteURL returns the URL of the repository's origin remote, reporting whether
// one is configured. A repository with no origin remote yields ("", false, nil).
// Any other failure is returned as an error.
func RemoteURL(repoDir string) (string, bool, error) {
	out, err := run(repoDir, "remote", "get-url", "origin")
	if err != nil {
		if strings.Contains(err.Error(), "No such remote") {
			return "", false, nil
		}
		return "", false, fmt.Errorf("git remote get-url origin: %w", err)
	}
	return strings.TrimSpace(out), true, nil
}
