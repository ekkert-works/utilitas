package version_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

func TestPlanLockstepBasesTheBumpOnTheHighestCurrentVersion(t *testing.T) {
	// Versions have drifted: api is ahead of web. A fix (patch) should bump from
	// the highest current version, converging both to that plus a patch.
	projects := []project.Project{
		{Name: "api", Version: "2.0.0", Root: "api", Language: project.Go},
		{Name: "web", Version: "1.5.0", Root: "web", Language: project.Go},
	}
	commits := []version.Commit{
		{Subject: "fix: correct web layout", Files: []string{"web/page.go"}},
	}

	entries, err := version.PlanLockstep(projects, commits)
	if err != nil {
		t.Fatalf("PlanLockstep: %v", err)
	}

	for _, e := range entries {
		if e.Next != "2.0.1" {
			t.Errorf("%s next = %q, want 2.0.1 (highest current 2.0.0 + patch)", e.Project.Name, e.Next)
		}
	}
}

func TestPlanLockstepMajorBumpFromBreakingChange(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Version: "1.2.0", Root: "api", Language: project.Go},
		{Name: "web", Version: "1.2.0", Root: "web", Language: project.Go},
	}
	commits := []version.Commit{
		{Subject: "fix: small web fix", Files: []string{"web/page.go"}},
		{Subject: "feat!: drop the legacy api", Files: []string{"api/handler.go"}},
	}

	entries, err := version.PlanLockstep(projects, commits)
	if err != nil {
		t.Fatalf("PlanLockstep: %v", err)
	}

	for _, e := range entries {
		if e.Next != "2.0.0" || e.Bump != version.Major {
			t.Errorf("%s plan = %s (%s), want 2.0.0 (major)", e.Project.Name, e.Next, e.Bump)
		}
	}
}

func TestPlanLockstepIsEmptyWithoutABump(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Version: "1.0.0", Root: "api", Language: project.Go},
	}
	commits := []version.Commit{
		{Subject: "docs: tidy the readme", Files: []string{"api/README.md"}},
		{Subject: "chore: bump ci", Files: []string{"api/ci.yml"}},
	}

	entries, err := version.PlanLockstep(projects, commits)
	if err != nil {
		t.Fatalf("PlanLockstep: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("PlanLockstep = %+v, want an empty plan (no bump)", entries)
	}
}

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
