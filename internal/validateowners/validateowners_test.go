package validateowners_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/owners"
	"github.com/ekkert/utilitas/internal/validateowners"
)

func TestValidateOwnersReturnsProblemsForDiscoveredFile(t *testing.T) {
	fsys := fstest.MapFS{
		"CODEOWNERS": &fstest.MapFile{Data: []byte("!vendor/   @org/vendor\n")},
	}

	problems, err := validateowners.ValidateOwners(fsys)

	require.NoError(t, err)
	require.Len(t, problems, 1)
	assert.Equal(t, owners.UnsupportedPattern, problems[0].Kind)
}

func TestValidateOwnersErrorsWhenNoCodeownersExists(t *testing.T) {
	_, err := validateowners.ValidateOwners(fstest.MapFS{})

	require.Error(t, err)
}
