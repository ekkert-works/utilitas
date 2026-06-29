package onboarding_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/onboarding"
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
