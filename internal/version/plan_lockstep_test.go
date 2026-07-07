package version_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

func TestPlanLockstepBumpsEveryProjectToOneVersion(t *testing.T) {
	// A single feat touches api; web is untouched. In lockstep both move together.
	projects := []project.Project{
		{Name: "api", Version: "1.0.0", Root: "api", Language: project.Go},
		{Name: "web", Version: "1.0.0", Root: "web", Language: project.Go},
	}
	commits := []version.Commit{
		{Subject: "feat: new api endpoint", Files: []string{"api/handler.go"}},
	}

	entries, err := version.PlanLockstep(projects, commits)
	if err != nil {
		t.Fatalf("PlanLockstep: %v", err)
	}

	byName := make(map[string]version.PlanEntry, len(entries))
	for _, e := range entries {
		byName[e.Project.Name] = e
	}
	if len(byName) != 2 {
		t.Fatalf("PlanLockstep planned %d projects, want api and web", len(byName))
	}
	for _, name := range []string{"api", "web"} {
		e := byName[name]
		if e.Next != "1.1.0" || e.Bump != version.Minor {
			t.Errorf("%s plan = %s (%s), want 1.1.0 (minor)", name, e.Next, e.Bump)
		}
	}
}
