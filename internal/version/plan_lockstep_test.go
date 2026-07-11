package version_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.NoError(t, err)

	for _, e := range entries {
		assert.Equalf(t, "2.0.1", e.Next, "%s next (highest current 2.0.0 + patch)", e.Project.Name)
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
	require.NoError(t, err)

	for _, e := range entries {
		assert.Equalf(t, "2.0.0", e.Next, "%s next", e.Project.Name)
		assert.Equalf(t, version.Major, e.Bump, "%s bump", e.Project.Name)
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
	require.NoError(t, err)
	assert.Empty(t, entries, "no bump should yield an empty plan")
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
	require.NoError(t, err)

	byName := make(map[string]version.PlanEntry, len(entries))
	for _, e := range entries {
		byName[e.Project.Name] = e
	}
	require.Len(t, byName, 2, "lockstep should plan both api and web")
	for _, name := range []string{"api", "web"} {
		e := byName[name]
		assert.Equalf(t, "1.1.0", e.Next, "%s next", name)
		assert.Equalf(t, version.Minor, e.Bump, "%s bump", name)
	}
}
