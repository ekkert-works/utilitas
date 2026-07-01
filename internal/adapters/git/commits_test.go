package git_test

import (
	"reflect"
	"testing"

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
	if err != nil {
		t.Fatalf("Commits: %v", err)
	}

	bySubject := make(map[string][]string)
	for _, c := range commits {
		bySubject[c.Subject] = c.Files
	}
	if len(commits) != 2 {
		t.Fatalf("got %d commits, want 2: %+v", len(commits), commits)
	}
	if !reflect.DeepEqual(bySubject["feat: add x"], []string{"x.go"}) {
		t.Errorf("feat commit files = %v, want [x.go]", bySubject["feat: add x"])
	}
	if !reflect.DeepEqual(bySubject["fix: tweak y"], []string{"y.go"}) {
		t.Errorf("fix commit files = %v, want [y.go]", bySubject["fix: tweak y"])
	}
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
	if err != nil {
		t.Fatalf("Commits: %v", err)
	}

	if len(commits) != 1 || commits[0].Subject != "feat: add x" {
		t.Fatalf("Commits = %+v, want only the feature commit since the merge base", commits)
	}
}
