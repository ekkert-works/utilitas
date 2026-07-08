package usecases_test

import (
	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
)

// commitSourceStub builds a usecases.CommitSource for tests. Unset seams default
// to "no commits" and "no tag", so a test wires only the seam it exercises.
type commitSourceStub struct {
	commits              func(ref string) ([]version.Commit, error)
	mostRecentTag        func() (string, bool, error)
	mostRecentProjectTag func(name string) (string, bool, error)
}

func (s commitSourceStub) source() usecases.CommitSource {
	commits := s.commits
	if commits == nil {
		commits = func(string) ([]version.Commit, error) { return nil, nil }
	}
	mostRecentTag := s.mostRecentTag
	if mostRecentTag == nil {
		mostRecentTag = func() (string, bool, error) { return "", false, nil }
	}
	mostRecentProjectTag := s.mostRecentProjectTag
	if mostRecentProjectTag == nil {
		mostRecentProjectTag = func(string) (string, bool, error) { return "", false, nil }
	}
	return usecases.CommitSource{
		Commits:              commits,
		MostRecentTag:        mostRecentTag,
		MostRecentProjectTag: mostRecentProjectTag,
	}
}

// fixedCommits returns a Commits seam that yields the given commits for any ref.
func fixedCommits(commits ...version.Commit) func(string) ([]version.Commit, error) {
	return func(string) ([]version.Commit, error) { return commits, nil }
}
