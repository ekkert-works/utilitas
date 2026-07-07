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

func TestMostRecentProjectTagReturnsLatestForThatProject(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")
	gitRun(t, dir, "tag", "-a", "api@1.0.0", "-m", "Release api 1.0.0")

	writeFile(t, dir, "a.txt", "2")
	gitCommit(t, dir, "feat: more api")
	gitRun(t, dir, "tag", "-a", "api@1.1.0", "-m", "Release api 1.1.0")

	// A more recent tag for a different project must not be chosen.
	writeFile(t, dir, "b.txt", "1")
	gitCommit(t, dir, "feat: web")
	gitRun(t, dir, "tag", "-a", "web@3.0.0", "-m", "Release web 3.0.0")

	tag, ok, err := git.MostRecentProjectTag(dir, "api")
	if err != nil {
		t.Fatalf("MostRecentProjectTag: %v", err)
	}
	if !ok {
		t.Fatal("MostRecentProjectTag ok = false, want api's latest tag")
	}
	if tag != "api@1.1.0" {
		t.Errorf("MostRecentProjectTag = %q, want api@1.1.0", tag)
	}
}

func TestMostRecentProjectTagReportsAbsenceWhenOnlyOtherProjectsTagged(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")
	gitRun(t, dir, "tag", "-a", "web@1.0.0", "-m", "Release web 1.0.0")

	tag, ok, err := git.MostRecentProjectTag(dir, "api")
	if err != nil {
		t.Fatalf("MostRecentProjectTag: %v", err)
	}
	if ok {
		t.Errorf("MostRecentProjectTag ok = true (tag %q), want false when api has no tag", tag)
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
