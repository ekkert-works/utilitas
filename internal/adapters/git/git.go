// Package git is the outbound adapter that reads change information from git by
// shelling out to the git binary.
package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// ChangedFiles returns the files that differ between the merge-base of ref and
// HEAD and the current working tree. ref is the base branch by default, or an
// explicit --since reference. Paths are relative to the repository root.
func ChangedFiles(repoDir, ref string) ([]string, error) {
	// "diff --merge-base ref" computes the merge base of ref and HEAD internally
	// and diffs it against the working tree, in one process rather than a
	// separate merge-base call followed by a diff.
	diff, err := run(repoDir, "diff", "--name-only", "--merge-base", ref)
	if err != nil {
		return nil, fmt.Errorf("git diff --merge-base %s: %w", ref, err)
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
