package git_test

import (
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/adapters/git"
)

func TestCommitStagesOnlyGivenFiles(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "seed.txt", "1")
	gitCommit(t, dir, "init")

	writeFile(t, dir, "utilitas.yaml", "version: 1.1.0\n")
	writeFile(t, dir, "CHANGELOG.md", "# Changelog\n")
	writeFile(t, dir, "unrelated.txt", "dirty") // present but not part of the release

	if err := git.CommitFiles(dir, "chore(release): thing@1.1.0", []string{"utilitas.yaml", "CHANGELOG.md"}); err != nil {
		t.Fatalf("CommitFiles: %v", err)
	}

	if subject := gitOut(t, dir, "log", "-1", "--pretty=%s"); subject != "chore(release): thing@1.1.0" {
		t.Errorf("commit subject = %q, want the release message", subject)
	}

	committed := gitOut(t, dir, "show", "--name-only", "--pretty=format:", "HEAD")
	for _, want := range []string{"utilitas.yaml", "CHANGELOG.md"} {
		if !strings.Contains(committed, want) {
			t.Errorf("commit is missing %q\n%s", want, committed)
		}
	}
	if strings.Contains(committed, "unrelated.txt") {
		t.Errorf("commit staged unrelated.txt, want only the given files\n%s", committed)
	}
	if status := gitOut(t, dir, "status", "--porcelain", "unrelated.txt"); status == "" {
		t.Error("unrelated.txt should remain uncommitted")
	}
}

func TestPushSendsCommitAndTagsToOrigin(t *testing.T) {
	origin := t.TempDir()
	gitRun(t, origin, "init", "--bare", "-b", "main")

	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")
	gitRun(t, dir, "remote", "add", "origin", origin)
	gitRun(t, dir, "push", "-u", "origin", "main")

	writeFile(t, dir, "b.txt", "2")
	gitCommit(t, dir, "chore(release): thing@1.1.0")
	if err := git.CreateTag(dir, "thing@1.1.0", "Release thing 1.1.0"); err != nil {
		t.Fatalf("CreateTag: %v", err)
	}

	if err := git.Push(dir); err != nil {
		t.Fatalf("Push: %v", err)
	}

	if subject := gitOut(t, origin, "log", "-1", "--pretty=%s", "main"); subject != "chore(release): thing@1.1.0" {
		t.Errorf("origin main subject = %q, want the release commit pushed", subject)
	}
	if typ := gitOut(t, origin, "for-each-ref", "--format=%(objecttype)", "refs/tags/thing@1.1.0"); typ != "tag" {
		t.Errorf("origin is missing the pushed annotated tag, got %q", typ)
	}
}
