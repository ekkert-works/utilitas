package git_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/adapters/git"
)

func TestCommitsInRange(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "seed.txt", "1")
	gitCommit(t, dir, "init")

	gitRun(t, dir, "checkout", "-b", "feature")
	writeFile(t, dir, "x.go", "1")
	gitCommit(t, dir, "feat: add x")
	writeFile(t, dir, "y.go", "1")
	gitCommit(t, dir, "fix: tweak y")

	commits, err := git.Commits(dir, "main")
	require.NoError(t, err)

	bySubject := make(map[string][]string)
	for _, c := range commits {
		bySubject[c.Subject] = c.Files
	}
	require.Len(t, commits, 2)
	assert.Equal(t, []string{"x.go"}, bySubject["feat: add x"], "feat commit files")
	assert.Equal(t, []string{"y.go"}, bySubject["fix: tweak y"], "fix commit files")
}

func TestCommitsCapturesBody(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "seed.txt", "1")
	gitCommit(t, dir, "init")

	gitRun(t, dir, "checkout", "-b", "feature")
	writeFile(t, dir, "x.go", "1")
	gitCommit(t, dir, "feat: paginate\n\nAdds a cursor.\n\nBREAKING CHANGE: list endpoints require a cursor.")

	commits, err := git.Commits(dir, "main")
	require.NoError(t, err)
	require.Len(t, commits, 1)

	c := commits[0]
	assert.Equal(t, "feat: paginate", c.Subject)
	assert.Contains(t, c.Body, "BREAKING CHANGE: list endpoints require a cursor.", "body should contain the BREAKING CHANGE footer")
	assert.Equal(t, []string{"x.go"}, c.Files)
}

func TestCommitsBodyEmptyWhenSubjectOnly(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "seed.txt", "1")
	gitCommit(t, dir, "init")

	gitRun(t, dir, "checkout", "-b", "feature")
	writeFile(t, dir, "x.go", "1")
	gitCommit(t, dir, "feat: subject only")

	commits, err := git.Commits(dir, "main")
	require.NoError(t, err)
	require.Len(t, commits, 1)

	c := commits[0]
	assert.Empty(t, c.Body, "body should be empty for a subject-only commit")
	assert.Equal(t, []string{"x.go"}, c.Files)
}

func TestCommitsFullHistoryWhenRefEmpty(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.go", "1")
	gitCommit(t, dir, "feat: add a")
	writeFile(t, dir, "b.go", "1")
	gitCommit(t, dir, "fix: fix b")

	commits, err := git.Commits(dir, "")
	require.NoError(t, err)

	subjects := make(map[string]bool)
	for _, c := range commits {
		subjects[c.Subject] = true
	}
	require.Len(t, commits, 2, "want the full history")
	assert.True(t, subjects["feat: add a"], "history should include feat: add a")
	assert.True(t, subjects["fix: fix b"], "history should include fix: fix b")
}

func TestCommitsComparesAgainstMergeBaseNotBaseTip(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "seed.txt", "1")
	gitCommit(t, dir, "init")

	gitRun(t, dir, "checkout", "-b", "feature")
	writeFile(t, dir, "x.go", "1")
	gitCommit(t, dir, "feat: add x")

	// main advances independently after the branch point.
	gitRun(t, dir, "checkout", "main")
	writeFile(t, dir, "m.go", "1")
	gitCommit(t, dir, "fix: main only")
	gitRun(t, dir, "checkout", "feature")

	commits, err := git.Commits(dir, "main")
	require.NoError(t, err)

	require.Len(t, commits, 1, "only the feature commit since the merge base")
	assert.Equal(t, "feat: add x", commits[0].Subject)
}
