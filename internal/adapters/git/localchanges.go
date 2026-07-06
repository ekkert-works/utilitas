package git

import "fmt"

// StagedFiles returns the files staged in the index relative to HEAD, so only
// changes added with "git add" count and unstaged working-tree edits do not.
// Paths are relative to the repository root.
func StagedFiles(repoDir string) ([]string, error) {
	diff, err := run(repoDir, "diff", "--name-only", "--cached")
	if err != nil {
		return nil, fmt.Errorf("git diff --cached: %w", err)
	}
	return nonEmptyLines(diff), nil
}
