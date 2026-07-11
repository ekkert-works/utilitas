package git_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ekkert/utilitas/internal/adapters/git"
)

func TestDetectBaseBranchFindsMain(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")

	assert.Equal(t, "main", git.DetectBaseBranch(dir))
}

func TestDetectBaseBranchReportsNoneWhenNeitherExists(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")
	gitRun(t, dir, "branch", "-m", "trunk") // rename main, leaving no main or master

	assert.Empty(t, git.DetectBaseBranch(dir), "no main or master should report empty")
}
