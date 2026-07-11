package git_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/adapters/git"
)

func TestChangedFilesBetweenBaseAndWorkingTree(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	writeFile(t, dir, "b.txt", "1")
	gitCommit(t, dir, "init")

	gitRun(t, dir, "checkout", "-b", "feature")
	writeFile(t, dir, "a.txt", "2")
	gitCommit(t, dir, "change a on the branch")
	writeFile(t, dir, "b.txt", "2") // uncommitted working-tree change

	files, err := git.ChangedFiles(dir, "main", "")
	require.NoError(t, err)

	// a.txt changed in a branch commit, b.txt in the working tree; both since main.
	for _, want := range []string{"a.txt", "b.txt"} {
		assert.Containsf(t, files, want, "should contain %q", want)
	}
}

func TestChangedFilesComparesAgainstMergeBaseNotBaseTip(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "seed.txt", "1")
	gitCommit(t, dir, "init")

	gitRun(t, dir, "checkout", "-b", "feature")
	writeFile(t, dir, "feature.txt", "1")
	gitCommit(t, dir, "feature change")

	// main advances independently after the branch point.
	gitRun(t, dir, "checkout", "main")
	writeFile(t, dir, "onmain.txt", "1")
	gitCommit(t, dir, "main-only change")
	gitRun(t, dir, "checkout", "feature")

	files, err := git.ChangedFiles(dir, "main", "")
	require.NoError(t, err)

	assert.Contains(t, files, "feature.txt", "should contain the feature-branch change")
	assert.NotContains(t, files, "onmain.txt", "must not contain the base's divergent commit")
}

func TestChangedFilesBetweenTwoCommits(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "seed.txt", "1")
	gitCommit(t, dir, "init")

	gitRun(t, dir, "checkout", "-b", "feature")
	writeFile(t, dir, "feature.txt", "1")
	gitCommit(t, dir, "feature change")

	// Back on main so HEAD is not the feature tip; the head argument must drive
	// the diff, not the checked-out branch.
	gitRun(t, dir, "checkout", "main")

	files, err := git.ChangedFiles(dir, "main", "feature")
	require.NoError(t, err)

	assert.Contains(t, files, "feature.txt", "the head argument should drive the diff")
}

func TestChangedFilesBetweenTwoCommitsIgnoresWorkingTree(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "seed.txt", "1")
	gitCommit(t, dir, "init")

	gitRun(t, dir, "checkout", "-b", "feature")
	writeFile(t, dir, "feature.txt", "1")
	gitCommit(t, dir, "feature change")

	writeFile(t, dir, "seed.txt", "2") // uncommitted working-tree modification

	files, err := git.ChangedFiles(dir, "main", "feature")
	require.NoError(t, err)

	assert.NotContains(t, files, "seed.txt", "must exclude the working-tree-only change")
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoErrorf(t, err, "git %v\n%s", args, out)
}

func gitInit(t *testing.T, dir string) {
	t.Helper()
	gitRun(t, dir, "init", "-b", "main")
	gitRun(t, dir, "config", "user.email", "test@example.com")
	gitRun(t, dir, "config", "user.name", "Test")
	gitRun(t, dir, "config", "commit.gpgsign", "false")
}

func gitCommit(t *testing.T, dir, message string) {
	t.Helper()
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-m", message)
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644))
}
