package git_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/adapters/git"
)

func TestMostRecentTagReturnsLatestReachable(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")
	gitRun(t, dir, "tag", "-a", "api@1.0.0", "-m", "Release api 1.0.0")

	writeFile(t, dir, "b.txt", "1")
	gitCommit(t, dir, "feat: add b")
	gitRun(t, dir, "tag", "-a", "api@1.1.0", "-m", "Release api 1.1.0")

	tag, ok, err := git.MostRecentTag(dir)
	if err != nil {
		t.Fatalf("MostRecentTag: %v", err)
	}
	if !ok {
		t.Fatal("MostRecentTag ok = false, want the latest tag")
	}
	if tag != "api@1.1.0" {
		t.Errorf("MostRecentTag = %q, want api@1.1.0", tag)
	}
}

func TestMostRecentTagReportsAbsenceWhenNoTags(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")

	tag, ok, err := git.MostRecentTag(dir)
	if err != nil {
		t.Fatalf("MostRecentTag: %v", err)
	}
	if ok {
		t.Errorf("MostRecentTag ok = true (tag %q), want false when no tags exist", tag)
	}
}
