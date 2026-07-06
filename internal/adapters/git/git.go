// Package git is the outbound adapter that reads change information from git by
// shelling out to the git binary.
package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// ChangedFiles returns the files that differ between the merge-base of base and
// the tip, and the tip. An empty head makes the tip the working tree, so
// committed branch changes and uncommitted edits both count; an explicit head
// makes the tip that commit, a pure commit-to-commit diff with no working tree.
// base is the base branch, from --base or the repository's detected default.
// Paths are relative to the repository root.
func ChangedFiles(repoDir, base, head string) ([]string, error) {
	// "diff --merge-base base [head]" computes the merge base internally and
	// diffs it against head (or the working tree when head is empty), in one
	// process rather than a separate merge-base call followed by a diff.
	refs := []string{base}
	if head != "" {
		refs = append(refs, head)
	}
	args := append([]string{"diff", "--name-only", "--merge-base"}, refs...)

	diff, err := run(repoDir, args...)
	if err != nil {
		return nil, fmt.Errorf("git diff --merge-base %s: %w", strings.Join(refs, " "), err)
	}
	return nonEmptyLines(diff), nil
}

// run executes a git command in repoDir and returns its stdout.
func run(repoDir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func nonEmptyLines(out string) []string {
	var lines []string
	for line := range strings.SplitSeq(out, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}
