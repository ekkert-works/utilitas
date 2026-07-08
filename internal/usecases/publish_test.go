package usecases_test

import (
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/publish"
	"github.com/ekkert/utilitas/internal/usecases"
)

// TestPublishSelectsReleasedProjectsPerRegistry checks that PlanPublish routes a
// Node project to npm and a Python project to PyPI.
func TestPublishSelectsReleasedProjectsPerRegistry(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json":   &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.0.0"}`)},
		"web/utilitas.yaml":  &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
		"svc/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"svc\"\nversion = \"3.0.0\"\n")},
		"svc/utilitas.yaml":  &fstest.MapFile{Data: []byte("version: 3.0.0\n")},
	}

	actions, err := usecases.PlanPublish(fsys, false)
	if err != nil {
		t.Fatalf("PlanPublish: %v", err)
	}

	kinds := map[string]publish.Kind{}
	for _, a := range actions {
		kinds[a.Project.Name] = a.Kind
	}
	if kinds["@org/web"] != publish.Npm {
		t.Errorf("web kind = %v, want npm", kinds["@org/web"])
	}
	if kinds["svc"] != publish.Pypi {
		t.Errorf("svc kind = %v, want pypi", kinds["svc"])
	}
}
