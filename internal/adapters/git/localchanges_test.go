package git_test

import (
	"slices"
	"testing"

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
	if err != nil {
		t.Fatalf("StagedFiles: %v", err)
	}

	if !slices.Contains(files, "staged.txt") {
		t.Errorf("StagedFiles = %v, want it to contain staged.txt", files)
	}
	if slices.Contains(files, "unstaged.txt") {
		t.Errorf("StagedFiles = %v, must exclude the unstaged unstaged.txt", files)
	}
}
