package publish_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/publish"
)

func TestPlanRoutesNodeToNpmWithManifestVersion(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json": &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.2.3"}`)},
	}
	projects := []project.Project{
		{Name: "@org/web", Language: project.Node, Root: "web"},
	}

	actions, err := publish.Plan(fsys, projects)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(actions) != 1 {
		t.Fatalf("want 1 action, got %d: %+v", len(actions), actions)
	}
	if actions[0].Kind != publish.Npm {
		t.Errorf("kind = %v, want Npm", actions[0].Kind)
	}
	if actions[0].Version != "1.2.3" {
		t.Errorf("version = %q, want the package.json version 1.2.3", actions[0].Version)
	}
}

func TestPlanRoutesGoToPublishedByTag(t *testing.T) {
	projects := []project.Project{
		{Name: "example.com/api", Language: project.Go, Root: "api"},
	}

	actions, err := publish.Plan(nil, projects)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(actions) != 1 || actions[0].Kind != publish.GoTag {
		t.Errorf("want a single GoTag action, got %+v", actions)
	}
}

func TestPlanRoutesPythonToPypiWithManifestVersion(t *testing.T) {
	fsys := fstest.MapFS{
		"svc/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"svc\"\nversion = \"3.0.0\"\n")},
	}
	projects := []project.Project{
		{Name: "svc", Language: project.Python, Root: "svc"},
	}

	actions, err := publish.Plan(fsys, projects)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(actions) != 1 {
		t.Fatalf("want 1 action, got %d: %+v", len(actions), actions)
	}
	if actions[0].Kind != publish.Pypi {
		t.Errorf("kind = %v, want Pypi", actions[0].Kind)
	}
	if actions[0].Version != "3.0.0" {
		t.Errorf("version = %q, want the pyproject.toml version 3.0.0", actions[0].Version)
	}
}

func TestPlanErrorsOnPythonVersionMismatch(t *testing.T) {
	fsys := fstest.MapFS{
		"svc/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"svc\"\nversion = \"3.0.0\"\n")},
	}
	projects := []project.Project{
		{Name: "svc", Language: project.Python, Root: "svc", Version: "9.9.9"},
	}

	_, err := publish.Plan(fsys, projects)
	if err == nil {
		t.Fatal("expected an error when pyproject.toml and utilitas.yaml versions disagree")
	}
	if !strings.Contains(err.Error(), "svc") {
		t.Errorf("error should name the project, got: %v", err)
	}
}

func TestPlanErrorsOnVersionMismatch(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json": &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.2.3"}`)},
	}
	projects := []project.Project{
		{Name: "@org/web", Language: project.Node, Root: "web", Version: "9.9.9"},
	}

	_, err := publish.Plan(fsys, projects)
	if err == nil {
		t.Fatal("expected an error when package.json and utilitas.yaml versions disagree")
	}
	if !strings.Contains(err.Error(), "@org/web") {
		t.Errorf("error should name the project, got: %v", err)
	}
}
