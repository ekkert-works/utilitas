package git_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/adapters/git"
)

func TestRemoteURLReturnsOriginURL(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	gitRun(t, dir, "remote", "add", "origin", "git@github.com:org/repo.git")

	url, ok, err := git.RemoteURL(dir)
	require.NoError(t, err)
	require.True(t, ok, "origin remote should be found")
	assert.Equal(t, "git@github.com:org/repo.git", url)
}

func TestRemoteURLReportsAbsence(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)

	_, ok, err := git.RemoteURL(dir)
	require.NoError(t, err)
	assert.False(t, ok, "no origin remote should be reported as absent")
}
