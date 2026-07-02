package version

import "strings"

// changelogTitle heads every generated changelog file.
const changelogTitle = "# Changelog"

// MergeIntoChangelog returns the contents of a changelog file with section
// prepended as the newest release, keeping a single title above the existing
// releases. An empty existing file is created with the title.
func MergeIntoChangelog(existing, section string) string {
	body := strings.TrimSpace(withoutTitle(existing))
	if body == "" {
		return changelogTitle + "\n\n" + section
	}
	return changelogTitle + "\n\n" + section + "\n" + body + "\n"
}

// withoutTitle drops the leading title line so it is not duplicated when the
// file is rewritten. Content that does not start with the title is left whole.
func withoutTitle(existing string) string {
	line, rest, found := strings.Cut(existing, "\n")
	if found && strings.TrimSpace(line) == changelogTitle {
		return rest
	}
	return existing
}
