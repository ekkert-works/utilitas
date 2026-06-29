package task_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

func TestResolvesLanguageDefaultCommand(t *testing.T) {
	p := project.Project{Language: project.Go}

	cmd, ok := task.ResolveCommand(p, "test")
	if !ok || cmd != "go test ./..." {
		t.Errorf("ResolveCommand(go, test) = (%q, %v), want (%q, true)", cmd, ok, "go test ./...")
	}
}

func TestConfigCommandOverridesDefault(t *testing.T) {
	p := project.Project{
		Language: project.Go,
		Tasks:    map[string]string{"test": "go test -race ./..."},
	}

	cmd, ok := task.ResolveCommand(p, "test")
	if !ok || cmd != "go test -race ./..." {
		t.Errorf("ResolveCommand(override) = (%q, %v), want the override", cmd, ok)
	}
}

func TestUnknownTaskIsNotResolved(t *testing.T) {
	p := project.Project{Language: project.Go}

	if _, ok := task.ResolveCommand(p, "deploy"); ok {
		t.Error("ResolveCommand resolved an unknown task")
	}
}
