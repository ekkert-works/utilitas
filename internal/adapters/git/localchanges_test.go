package git_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/adapters/git"
)

func TestStagedFilesReturnsStagedNotUnstaged(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "seed.txt", "1")
	gitCommit(t, dir, "init")

	writeFile(t, dir, "staged.txt", "1")
	gitRun(t, dir, "add", "staged.txt")
	writeFile(t, dir, "unstaged.txt", "1") // written but never added

	files, err := git.StagedFiles(dir)
	require.NoError(t, err)

	assert.Contains(t, files, "staged.txt", "should contain the staged file")
	assert.NotContains(t, files, "unstaged.txt", "must exclude the unstaged file")
}

func TestUncommittedFilesReturnsStagedAndUnstagedNotCommitted(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "tracked.txt", "1")
	gitCommit(t, dir, "init")

	writeFile(t, dir, "committed.txt", "1")
	gitCommit(t, dir, "commit a file on the branch")

	writeFile(t, dir, "staged.txt", "1")
	gitRun(t, dir, "add", "staged.txt")
	writeFile(t, dir, "tracked.txt", "2") // modified but not re-staged

	files, err := git.UncommittedFiles(dir)
	require.NoError(t, err)

	for _, want := range []string{"staged.txt", "tracked.txt"} {
		assert.Containsf(t, files, want, "should contain %q", want)
	}
	assert.NotContains(t, files, "committed.txt", "must exclude the committed file")
}
