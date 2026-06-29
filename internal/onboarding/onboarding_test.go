package onboarding_test

import (
	"strings"
	"testing"
	"testing/fstest"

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
	t.Fatalf("no action for path %q in %+v", path, actions)
	return onboarding.Action{}
}

func TestPlanGitignoresCacheWhenAbsent(t *testing.T) {
	fsys := fstest.MapFS{
		".gitignore": &fstest.MapFile{Data: []byte("/bin/\n")},
	}

	actions, err := onboarding.Plan(fsys, nil)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	a := actionFor(t, actions, ".gitignore")
	if !a.Pending {
		t.Error("gitignore action should be pending when .utilitas/ is absent")
	}
	if !strings.Contains(a.Content, ".utilitas/") {
		t.Errorf("new content should ignore the cache dir:\n%s", a.Content)
	}
	if !strings.Contains(a.Content, "/bin/") {
		t.Errorf("new content should preserve existing lines:\n%s", a.Content)
	}
}

func TestPlanSkipsGitignoreWhenAlreadyIgnored(t *testing.T) {
	fsys := fstest.MapFS{
		".gitignore": &fstest.MapFile{Data: []byte("/bin/\n.utilitas/\n")},
	}

	actions, err := onboarding.Plan(fsys, nil)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	if actionFor(t, actions, ".gitignore").Pending {
		t.Error("gitignore action should be skipped when .utilitas/ is already ignored")
	}
}

func TestPlanCreatesCodeownersWhenMissing(t *testing.T) {
	fsys := fstest.MapFS{".gitignore": &fstest.MapFile{Data: []byte("")}}

	actions, err := onboarding.Plan(fsys, nil)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	a := actionFor(t, actions, "CODEOWNERS")
	if !a.Pending {
		t.Error("CODEOWNERS action should be pending when none exists")
	}
	if !strings.Contains(a.Content, "#") {
		t.Errorf("CODEOWNERS template should be commented:\n%s", a.Content)
	}
}

func TestPlanSkipsCodeownersWhenPresent(t *testing.T) {
	fsys := fstest.MapFS{
		".github/CODEOWNERS": &fstest.MapFile{Data: []byte("* @org/team\n")},
	}

	actions, err := onboarding.Plan(fsys, nil)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	if actionFor(t, actions, "CODEOWNERS").Pending {
		t.Error("CODEOWNERS action should be skipped when one already exists")
	}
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
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	if !actionFor(t, actions, "api/utilitas.yaml").Pending {
		t.Error("api lacks utilitas.yaml, so its scaffold should be pending")
	}
	if actionFor(t, actions, "web/utilitas.yaml").Pending {
		t.Error("web already has utilitas.yaml, so its scaffold should be skipped")
	}
}

func TestScaffoldContentHasNameVersionAndTasks(t *testing.T) {
	projects := []project.Project{{Name: "api", Root: "api", Language: project.Go}}

	actions, err := onboarding.Plan(fstest.MapFS{}, projects)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	content := actionFor(t, actions, "api/utilitas.yaml").Content
	for _, want := range []string{"name: api", "version: 0.1.0", "tasks:", "go build ./...", "go test ./..."} {
		if !strings.Contains(content, want) {
			t.Errorf("scaffold should contain %q:\n%s", want, content)
		}
	}
}
