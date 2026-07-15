package planonboarding_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/planonboarding"
)

// TestOnboardingPlansWorkspaceSetup checks that PlanOnboarding scaffolds a config
// for a project that lacks one and offers example commands.
func TestOnboardingPlansWorkspaceSetup(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n")},
	}

	plan, err := planonboarding.PlanOnboarding(fsys)
	require.NoError(t, err)

	scaffoldsConfig := false
	for _, action := range plan.Actions {
		if action.Path == "api/utilitas.yaml" {
			scaffoldsConfig = true
		}
	}
	assert.True(t, scaffoldsConfig, "plan should scaffold api/utilitas.yaml")

	hasExample := false
	for _, example := range plan.Examples {
		if strings.Contains(example, "utilitas run test") {
			hasExample = true
		}
	}
	assert.True(t, hasExample, "plan should include example commands")
}
