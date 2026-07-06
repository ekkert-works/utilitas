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
	if err != nil {
		t.Fatalf("UncommittedFiles: %v", err)
	}

	for _, want := range []string{"staged.txt", "tracked.txt"} {
		if !slices.Contains(files, want) {
			t.Errorf("UncommittedFiles = %v, want it to contain %q", files, want)
		}
	}
	if slices.Contains(files, "committed.txt") {
		t.Errorf("UncommittedFiles = %v, must exclude the committed committed.txt", files)
	}
}
