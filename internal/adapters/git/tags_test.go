package git_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/adapters/git"
)

func TestCreateTagAnnotatesHead(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")

	require.NoError(t, git.CreateTag(dir, "api@1.1.0", "Release api 1.1.0"))

	// An annotated tag creates a tag object; a lightweight one points straight at
	// the commit. for-each-ref sidesteps the "@" in the ref name.
	assert.Equal(t, "tag", gitOut(t, dir, "for-each-ref", "--format=%(objecttype)", "refs/tags/api@1.1.0"), "tag should be annotated")
	assert.Equal(t, "Release api 1.1.0", gitOut(t, dir, "for-each-ref", "--format=%(contents:subject)", "refs/tags/api@1.1.0"), "tag message")
}

func TestCreateTagFailsWhenTagExists(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")

	require.NoError(t, git.CreateTag(dir, "api@1.1.0", "Release api 1.1.0"), "first CreateTag")
	require.Error(t, git.CreateTag(dir, "api@1.1.0", "Release api 1.1.0"), "second CreateTag on an existing tag should error")
}

func TestTagExistsReportsPresence(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")

	exists, err := git.TagExists(dir, "api@1.1.0")
	require.NoError(t, err, "TagExists before create")
	require.False(t, exists, "TagExists should be false before the tag is created")

	require.NoError(t, git.CreateTag(dir, "api@1.1.0", "Release api 1.1.0"))

	exists, err = git.TagExists(dir, "api@1.1.0")
	require.NoError(t, err, "TagExists after create")
	require.True(t, exists, "TagExists should be true after the tag is created")
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoErrorf(t, err, "git %v\n%s", args, out)
	return strings.TrimSpace(string(out))
}
