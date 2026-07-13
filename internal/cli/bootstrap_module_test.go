package cli

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func constRemote(url string, found bool) func() (string, bool, error) {
	return func() (string, bool, error) { return url, found, nil }
}

func TestResolveModulePathUsesFlagOverRemote(t *testing.T) {
	remote := func() (string, bool, error) {
		t.Fatal("remote should not be consulted when --module is set")
		return "", false, nil
	}

	got, err := resolveModulePath("payments", "example.com/myrepo", remote)
	require.NoError(t, err)
	assert.Equal(t, "example.com/myrepo/payments", got)
}

func TestResolveModulePathDerivesFromRemote(t *testing.T) {
	got, err := resolveModulePath("payments", "", constRemote("git@github.com:org/repo.git", true))
	require.NoError(t, err)
	assert.Equal(t, "github.com/org/repo/payments", got)
}

func TestResolveModulePathErrorsWithoutFlagOrRemote(t *testing.T) {
	_, err := resolveModulePath("payments", "", constRemote("", false))
	assert.Error(t, err, "without --module and without a remote the module path cannot be resolved")
}

func TestResolveModulePathPropagatesRemoteError(t *testing.T) {
	remote := func() (string, bool, error) { return "", false, errors.New("git failed") }
	_, err := resolveModulePath("payments", "", remote)
	assert.Error(t, err, "a remote lookup failure should propagate")
}
