package git_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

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
	if err != nil {
		t.Fatalf("ChangedFiles: %v", err)
	}

	// a.txt changed in a branch commit, b.txt in the working tree; both since main.
	for _, want := range []string{"a.txt", "b.txt"} {
		if !slices.Contains(files, want) {
			t.Errorf("ChangedFiles = %v, want it to contain %q", files, want)
		}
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
	if err != nil {
		t.Fatalf("ChangedFiles: %v", err)
	}

	if !slices.Contains(files, "feature.txt") {
		t.Errorf("ChangedFiles = %v, want it to contain feature.txt", files)
	}
	if slices.Contains(files, "onmain.txt") {
		t.Errorf("ChangedFiles = %v, must not contain the base's divergent commit onmain.txt", files)
	}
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
	if err != nil {
		t.Fatalf("ChangedFiles: %v", err)
	}

	if !slices.Contains(files, "feature.txt") {
		t.Errorf("ChangedFiles = %v, want it to contain feature.txt", files)
	}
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
	if err != nil {
		t.Fatalf("ChangedFiles: %v", err)
	}

	if slices.Contains(files, "seed.txt") {
		t.Errorf("ChangedFiles = %v, must exclude the working-tree-only change to seed.txt", files)
	}
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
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
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
