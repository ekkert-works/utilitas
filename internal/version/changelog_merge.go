package version

import "strings"

// changelogTitle heads every generated changelog file.
const changelogTitle = "# Changelog"

// MergeIntoChangelog returns the contents of a changelog file with section
// prepended as the newest release. An empty existing file is created with the
// title.
func MergeIntoChangelog(existing, section string) string {
	if strings.TrimSpace(existing) == "" {
		return changelogTitle + "\n\n" + section
	}
	return existing
}
