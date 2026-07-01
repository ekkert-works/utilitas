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
	// "ref..HEAD" is the commits reachable from HEAD but not from ref, which
	// equals merge-base(ref, HEAD)..HEAD: ref's divergent commits are unreachable
	// from HEAD, so no separate merge-base call is needed.
	out, err := run(repoDir, "log", "--pretty=format:"+recordSeparator+"%s", "--name-only", ref+"..HEAD")
	if err != nil {
		return nil, fmt.Errorf("git log %s..HEAD: %w", ref, err)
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
