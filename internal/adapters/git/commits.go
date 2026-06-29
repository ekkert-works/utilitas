package git

import (
	"fmt"
	"strings"
)

// recordSeparator (ASCII RS) prefixes each commit in the log output, so commits
// can be split apart without colliding with subject or file-name text.
const recordSeparator = "\x1e"

// Commit is a commit considered for versioning: its subject and changed files.
type Commit struct {
	Subject string
	Files   []string
}

// Commits returns the commits between the merge-base of ref and HEAD and HEAD,
// each with its subject line and the files it changed.
func Commits(repoDir, ref string) ([]Commit, error) {
	base, err := run(repoDir, "merge-base", ref, "HEAD")
	if err != nil {
		return nil, fmt.Errorf("git merge-base %s HEAD: %w", ref, err)
	}

	rangeSpec := strings.TrimSpace(base) + "..HEAD"
	out, err := run(repoDir, "log", "--pretty=format:"+recordSeparator+"%s", "--name-only", rangeSpec)
	if err != nil {
		return nil, fmt.Errorf("git log: %w", err)
	}
	return parseCommits(out), nil
}

func parseCommits(out string) []Commit {
	var commits []Commit
	for chunk := range strings.SplitSeq(out, recordSeparator) {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}

		lines := strings.Split(chunk, "\n")
		commits = append(commits, Commit{
			Subject: strings.TrimSpace(lines[0]),
			Files:   nonEmptyLinesIn(lines[1:]),
		})
	}
	return commits
}

func nonEmptyLinesIn(lines []string) []string {
	var files []string
	for _, line := range lines {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			files = append(files, trimmed)
		}
	}
	return files
}
