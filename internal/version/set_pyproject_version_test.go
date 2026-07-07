package version_test

import (
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/version"
)

func TestSetPyprojectVersionUpdatesProjectVersion(t *testing.T) {
	existing := `[build-system]
requires = ["hatchling"]

[project]
name = "svc"
# the version we ship
version = "1.0.0"
dependencies = ["requests>=2"]
`
	want := strings.Replace(existing, "1.0.0", "1.1.0", 1)

	got, err := version.SetPyprojectVersion(existing, "1.1.0")
	if err != nil {
		t.Fatalf("SetPyprojectVersion: %v", err)
	}
	if got != want {
		t.Errorf("did not preserve everything but the version value\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestSetPyprojectVersionLeavesOtherTableVersionUntouched(t *testing.T) {
	existing := `[tool.poetry]
version = "0.0.1"

[project]
name = "svc"
version = "1.0.0"
`
	got, err := version.SetPyprojectVersion(existing, "1.1.0")
	if err != nil {
		t.Fatalf("SetPyprojectVersion: %v", err)
	}

	if !strings.Contains(got, `version = "0.0.1"`) {
		t.Errorf("the [tool.poetry] version was changed:\n%s", got)
	}
	if !strings.Contains(got, `version = "1.1.0"`) {
		t.Errorf("the [project] version was not updated to 1.1.0:\n%s", got)
	}
}

func TestSetPyprojectVersionErrorsWhenNoProjectVersion(t *testing.T) {
	existing := `[project]
name = "svc"
dynamic = ["version"]
`
	_, err := version.SetPyprojectVersion(existing, "1.1.0")
	if err == nil {
		t.Fatal("expected an error when pyproject.toml has no [project] version, got nil")
	}
}
