package git

import "fmt"

// CommitFiles stages exactly the given workspace-relative files and records one
// commit carrying message. It stages only those paths, so unrelated working-tree
// changes stay out of the release commit.
func CommitFiles(repoDir, message string, files []string) error {
	args := append([]string{"add", "--"}, files...)
	if _, err := run(repoDir, args...); err != nil {
		return fmt.Errorf("git add: %w", err)
	}
	if _, err := run(repoDir, "commit", "-m", message); err != nil {
		return fmt.Errorf("git commit: %w", err)
	}
	return nil
}

// Push publishes the current branch and the annotated tags reachable from the
// pushed commits to the branch's remote. The release tags sit on the pushed
// commit, so --follow-tags carries the commit and its tags in one push.
func Push(repoDir string) error {
	if _, err := run(repoDir, "push", "--follow-tags"); err != nil {
		return fmt.Errorf("git push --follow-tags: %w", err)
	}
	return nil
}
