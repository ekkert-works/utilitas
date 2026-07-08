package usecases_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/usecases"
)

// TestOnboardingPlansWorkspaceSetup checks that PlanOnboarding scaffolds a config
// for a project that lacks one and offers example commands.
func TestOnboardingPlansWorkspaceSetup(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n")},
	}

	plan, err := usecases.PlanOnboarding(fsys)
	if err != nil {
		t.Fatalf("PlanOnboarding: %v", err)
	}

	scaffoldsConfig := false
	for _, action := range plan.Actions {
		if action.Path == "api/utilitas.yaml" {
			scaffoldsConfig = true
		}
	}
	if !scaffoldsConfig {
		t.Errorf("plan should scaffold api/utilitas.yaml; actions=%v", plan.Actions)
	}

	hasExample := false
	for _, example := range plan.Examples {
		if strings.Contains(example, "utilitas run test") {
			hasExample = true
		}
	}
	if !hasExample {
		t.Errorf("plan should include example commands; examples=%v", plan.Examples)
	}
}
