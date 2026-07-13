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
