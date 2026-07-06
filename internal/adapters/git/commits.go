package git

import (
	"fmt"
	"strings"
)

// recordSeparator (ASCII RS) prefixes each commit in the log output, so commits
// can be split apart without colliding with subject, body, or file-name text.
const recordSeparator = "\x1e"

// unitSeparator (ASCII US) fences the body between the subject and the file list,
// so a multi-line body cannot be mistaken for file names.
const unitSeparator = "\x1f"

// Commit is a commit considered for versioning: its subject, body, and changed
// files. The body carries any BREAKING CHANGE footer.
type Commit struct {
	Subject string
	Body    string
	Files   []string
}

// Commits returns the commits between the merge-base of ref and HEAD and HEAD,
// each with its subject line and the files it changed. An empty ref returns the
// full history reachable from HEAD, which the release commands use for an initial
// release when the repository has no tags.
func Commits(repoDir, ref string) ([]Commit, error) {
	// "ref..HEAD" is the commits reachable from HEAD but not from ref, which
	// equals merge-base(ref, HEAD)..HEAD: ref's divergent commits are unreachable
	// from HEAD, so no separate merge-base call is needed.
	revisions := ref + "..HEAD"
	if ref == "" {
		revisions = "HEAD"
	}
	format := recordSeparator + "%s" + unitSeparator + "%b" + unitSeparator
	out, err := run(repoDir, "log", "--pretty=format:"+format, "--name-only", revisions)
	if err != nil {
		return nil, fmt.Errorf("git log %s: %w", revisions, err)
	}
	return parseCommits(out), nil
}

func parseCommits(out string) []Commit {
	var commits []Commit
	for chunk := range strings.SplitSeq(out, recordSeparator) {
		if strings.TrimSpace(chunk) == "" {
			continue
		}

		subject, rest, _ := strings.Cut(chunk, unitSeparator)
		body, filesBlock, _ := strings.Cut(rest, unitSeparator)
		commits = append(commits, Commit{
			Subject: strings.TrimSpace(subject),
			Body:    strings.TrimSpace(body),
			Files:   nonEmptyLinesIn(strings.Split(filesBlock, "\n")),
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
