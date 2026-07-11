package git_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

	require.NoError(t, git.CommitFiles(dir, "chore(release): thing@1.1.0", []string{"utilitas.yaml", "CHANGELOG.md"}))

	assert.Equal(t, "chore(release): thing@1.1.0", gitOut(t, dir, "log", "-1", "--pretty=%s"), "commit subject")

	committed := gitOut(t, dir, "show", "--name-only", "--pretty=format:", "HEAD")
	for _, want := range []string{"utilitas.yaml", "CHANGELOG.md"} {
		assert.Containsf(t, committed, want, "commit is missing %q", want)
	}
	assert.NotContains(t, committed, "unrelated.txt", "commit should stage only the given files")
	assert.NotEmpty(t, gitOut(t, dir, "status", "--porcelain", "unrelated.txt"), "unrelated.txt should remain uncommitted")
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
	require.NoError(t, git.CreateTag(dir, "thing@1.1.0", "Release thing 1.1.0"))

	require.NoError(t, git.Push(dir))

	assert.Equal(t, "chore(release): thing@1.1.0", gitOut(t, origin, "log", "-1", "--pretty=%s", "main"), "origin main subject")
	assert.Equal(t, "tag", gitOut(t, origin, "for-each-ref", "--format=%(objecttype)", "refs/tags/thing@1.1.0"), "origin should have the pushed annotated tag")
}
