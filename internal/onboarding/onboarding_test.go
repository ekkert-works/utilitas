package onboarding_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/onboarding"
	"github.com/ekkert/utilitas/internal/project"
)

func actionFor(t *testing.T, actions []onboarding.Action, path string) onboarding.Action {
	t.Helper()
	for _, a := range actions {
		if a.Path == path {
			return a
		}
	}
	require.Failf(t, "action not found", "no action for path %q in %+v", path, actions)
	return onboarding.Action{}
}

func TestPlanGitignoresCacheWhenAbsent(t *testing.T) {
	fsys := fstest.MapFS{
		".gitignore": &fstest.MapFile{Data: []byte("/bin/\n")},
	}

	actions, err := onboarding.Plan(fsys, nil)
	require.NoError(t, err)

	a := actionFor(t, actions, ".gitignore")
	assert.True(t, a.Pending, "gitignore action should be pending when .utilitas/ is absent")
	assert.Contains(t, a.Content, ".utilitas/", "new content should ignore the cache dir")
	assert.Contains(t, a.Content, "/bin/", "new content should preserve existing lines")
}

func TestPlanSkipsGitignoreWhenAlreadyIgnored(t *testing.T) {
	fsys := fstest.MapFS{
		".gitignore": &fstest.MapFile{Data: []byte("/bin/\n.utilitas/\n")},
	}

	actions, err := onboarding.Plan(fsys, nil)
	require.NoError(t, err)

	assert.False(t, actionFor(t, actions, ".gitignore").Pending, "gitignore action should be skipped when .utilitas/ is already ignored")
}

func TestPlanCreatesCodeownersWhenMissing(t *testing.T) {
	fsys := fstest.MapFS{".gitignore": &fstest.MapFile{Data: []byte("")}}

	actions, err := onboarding.Plan(fsys, nil)
	require.NoError(t, err)

	a := actionFor(t, actions, "CODEOWNERS")
	assert.True(t, a.Pending, "CODEOWNERS action should be pending when none exists")
	assert.Contains(t, a.Content, "#", "CODEOWNERS template should be commented")
}

func TestPlanSkipsCodeownersWhenPresent(t *testing.T) {
	fsys := fstest.MapFS{
		".github/CODEOWNERS": &fstest.MapFile{Data: []byte("* @org/team\n")},
	}

	actions, err := onboarding.Plan(fsys, nil)
	require.NoError(t, err)

	assert.False(t, actionFor(t, actions, "CODEOWNERS").Pending, "CODEOWNERS action should be skipped when one already exists")
}

func TestPlanScaffoldsConfigForProjectsWithoutOne(t *testing.T) {
	fsys := fstest.MapFS{
		"web/utilitas.yaml": &fstest.MapFile{Data: []byte("name: web\n")},
	}
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
		{Name: "web", Root: "web", Language: project.Node},
	}

	actions, err := onboarding.Plan(fsys, projects)
	require.NoError(t, err)

	assert.True(t, actionFor(t, actions, "api/utilitas.yaml").Pending, "api lacks utilitas.yaml, so its scaffold should be pending")
	assert.False(t, actionFor(t, actions, "web/utilitas.yaml").Pending, "web already has utilitas.yaml, so its scaffold should be skipped")
}

func TestExamplesReferenceADiscoveredProject(t *testing.T) {
	projects := []project.Project{{Name: "api", Root: "services/api", Language: project.Go}}

	joined := strings.Join(onboarding.Examples(projects), "\n")
	assert.Contains(t, joined, "services/api", "examples should reference a discovered project")
	assert.Contains(t, joined, "utilitas run test", "examples should include the common commands")
}

func TestExamplesFallBackToGenericWhenNoProjects(t *testing.T) {
	examples := onboarding.Examples(nil)

	require.NotEmpty(t, examples, "expected example commands even with no projects")
	assert.Contains(t, strings.Join(examples, "\n"), "utilitas list", "generic examples should still include the common commands")
}

func TestScaffoldContentHasNameVersionAndTasks(t *testing.T) {
	projects := []project.Project{{Name: "api", Root: "api", Language: project.Go}}

	actions, err := onboarding.Plan(fstest.MapFS{}, projects)
	require.NoError(t, err)

	content := actionFor(t, actions, "api/utilitas.yaml").Content
	for _, want := range []string{"name: api", "version: 0.1.0", "tasks:", "go build ./...", "go test ./..."} {
		assert.Containsf(t, content, want, "scaffold should contain %q", want)
	}
}
