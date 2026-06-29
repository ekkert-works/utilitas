package git_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/adapters/git"
)

func TestDetectBaseBranchFindsMain(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")

	if got := git.DetectBaseBranch(dir); got != "main" {
		t.Errorf("DetectBaseBranch = %q, want main", got)
	}
}

func TestDetectBaseBranchReportsNoneWhenNeitherExists(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")
	gitRun(t, dir, "branch", "-m", "trunk") // rename main, leaving no main or master

	if got := git.DetectBaseBranch(dir); got != "" {
		t.Errorf("DetectBaseBranch = %q, want empty", got)
	}
}
