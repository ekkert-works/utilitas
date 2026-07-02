package git_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/adapters/git"
)

func TestCreateTagAnnotatesHead(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")

	if err := git.CreateTag(dir, "api@1.1.0", "Release api 1.1.0"); err != nil {
		t.Fatalf("CreateTag: %v", err)
	}

	// An annotated tag creates a tag object; a lightweight one points straight at
	// the commit. for-each-ref sidesteps the "@" in the ref name.
	if typ := gitOut(t, dir, "for-each-ref", "--format=%(objecttype)", "refs/tags/api@1.1.0"); typ != "tag" {
		t.Errorf("tag object type = %q, want tag (annotated)", typ)
	}
	if msg := gitOut(t, dir, "for-each-ref", "--format=%(contents:subject)", "refs/tags/api@1.1.0"); msg != "Release api 1.1.0" {
		t.Errorf("tag message = %q, want %q", msg, "Release api 1.1.0")
	}
}

func TestCreateTagFailsWhenTagExists(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")

	if err := git.CreateTag(dir, "api@1.1.0", "Release api 1.1.0"); err != nil {
		t.Fatalf("first CreateTag: %v", err)
	}
	if err := git.CreateTag(dir, "api@1.1.0", "Release api 1.1.0"); err == nil {
		t.Fatal("second CreateTag on an existing tag returned nil, want an error")
	}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
