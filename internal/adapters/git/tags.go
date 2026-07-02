package git

import "fmt"

// CreateTag creates an annotated tag named name on HEAD, carrying message. It
// tags the current commit and does not push. Tagging a name that already exists
// is an error.
func CreateTag(repoDir, name, message string) error {
	if _, err := run(repoDir, "tag", "-a", name, "-m", message); err != nil {
		return fmt.Errorf("git tag -a %s: %w", name, err)
	}
	return nil
}
