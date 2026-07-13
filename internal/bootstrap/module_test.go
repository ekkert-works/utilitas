package bootstrap_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/bootstrap"
)

func TestModulePrefixFromScpStyleRemote(t *testing.T) {
	prefix, err := bootstrap.ModulePrefixFromRemote("git@github.com:org/repo.git")
	require.NoError(t, err)
	assert.Equal(t, "github.com/org/repo", prefix)
}

func TestModulePrefixFromHttpsRemote(t *testing.T) {
	for _, remote := range []string{
		"https://github.com/org/repo.git",
		"https://github.com/org/repo",
	} {
		prefix, err := bootstrap.ModulePrefixFromRemote(remote)
		require.NoErrorf(t, err, "remote %q should parse", remote)
		assert.Equalf(t, "github.com/org/repo", prefix, "remote %q", remote)
	}
}

func TestModulePrefixRejectsUnparseableRemote(t *testing.T) {
	for _, remote := range []string{"", "   ", "justtext"} {
		_, err := bootstrap.ModulePrefixFromRemote(remote)
		require.Errorf(t, err, "remote %q has no host/path and should be rejected", remote)
	}
}
