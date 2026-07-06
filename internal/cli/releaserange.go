package cli

import (
	"github.com/ekkert/utilitas/internal/adapters/git"
	"github.com/ekkert/utilitas/internal/version"
)

// releaseRange resolves the commit-range base for the release commands (version,
// tag, changelog). An explicit --since wins; then an explicit --base; otherwise
// the most recent release tag reachable from HEAD; and finally the empty string
// when the repository has no tags, which Commits treats as the full history for
// an initial release. lastTag is called only when neither --since nor --base is
// given, so an explicit ref spawns no git process to look up a tag it would
// discard.
func releaseRange(since, base string, lastTag func() (string, bool)) string {
	switch {
	case since != "":
		return since
	case base != "":
		return base
	}
	if tag, ok := lastTag(); ok {
		return tag
	}
	return ""
}

// releaseCommits resolves the commit range for the release commands and returns
// the commits in it. With neither --since nor --base given, the range starts at
// the most recent release tag, or spans the full history when the repository has
// no tags. It is the shared edge wiring behind version, tag, and changelog.
func releaseCommits(root, since, base string) ([]version.Commit, error) {
	var tagErr error
	lastTag := func() (string, bool) {
		tag, ok, err := git.MostRecentTag(root)
		tagErr = err
		return tag, ok
	}
	ref := releaseRange(since, base, lastTag)
	if tagErr != nil {
		return nil, tagErr
	}

	gitCommits, err := git.Commits(root, ref)
	if err != nil {
		return nil, err
	}
	commits := make([]version.Commit, len(gitCommits))
	for i, c := range gitCommits {
		commits[i] = version.Commit{Subject: c.Subject, Body: c.Body, Files: c.Files}
	}
	return commits, nil
}
