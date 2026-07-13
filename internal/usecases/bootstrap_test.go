package usecases_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/usecases"
)

func TestBootstrapRepoReturnsRootActions(t *testing.T) {
	actions, err := usecases.BootstrapRepo(fstest.MapFS{}, "myrepo", "1.26.4")
	require.NoError(t, err)

	pending := map[string]bool{}
	for _, a := range actions {
		pending[a.Path] = a.Pending
	}
	assert.True(t, pending["myrepo/go.work"], "plan should scaffold go.work")
	assert.True(t, pending["myrepo/utilitas.yaml"], "plan should scaffold the workspace config")
}
