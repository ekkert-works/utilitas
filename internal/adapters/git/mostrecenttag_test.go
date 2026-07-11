package git_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.NoError(t, err)
	require.True(t, ok, "want the latest tag")
	assert.Equal(t, "api@1.1.0", tag)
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
	require.NoError(t, err)
	require.True(t, ok, "want api's latest tag")
	assert.Equal(t, "api@1.1.0", tag)
}

func TestMostRecentProjectTagReportsAbsenceWhenOnlyOtherProjectsTagged(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")
	gitRun(t, dir, "tag", "-a", "web@1.0.0", "-m", "Release web 1.0.0")

	tag, ok, err := git.MostRecentProjectTag(dir, "api")
	require.NoError(t, err)
	assert.Falsef(t, ok, "want false when api has no tag (got tag %q)", tag)
}

func TestMostRecentTagReportsAbsenceWhenNoTags(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	writeFile(t, dir, "a.txt", "1")
	gitCommit(t, dir, "init")

	tag, ok, err := git.MostRecentTag(dir)
	require.NoError(t, err)
	assert.Falsef(t, ok, "want false when no tags exist (got tag %q)", tag)
}
