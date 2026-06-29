package graph_test

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

func TestInfersGoEdgesFromGoModRequires(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod": &fstest.MapFile{Data: []byte(
			"module github.com/org/repo/api\n\ngo 1.26\n\nrequire (\n\tgithub.com/org/repo/db v0.0.0\n\tgithub.com/external/lib v1.2.3\n)\n")},
		"db/go.mod": &fstest.MapFile{Data: []byte("module github.com/org/repo/db\n\ngo 1.26\n")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// The require on an external module is dropped; only the in-repo edge remains.
	deps := g.Dependencies("github.com/org/repo/api")
	want := []string{"github.com/org/repo/db"}
	if !reflect.DeepEqual(deps, want) {
		t.Errorf("Dependencies(api) = %#v, want %#v", deps, want)
	}
}

func TestExplicitDependsOnAugmentsInferredEdges(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod":            &fstest.MapFile{Data: []byte("module github.com/org/api\n\nrequire github.com/org/db v0.0.0\n")},
		"api/utilitas.yaml":     &fstest.MapFile{Data: []byte("depends_on:\n  - worker\n  - github.com/org/db\n")},
		"db/go.mod":             &fstest.MapFile{Data: []byte("module github.com/org/db\n")},
		"worker/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"worker\"\n")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// worker is added (cross-language, not inferable); the explicit github.com/org/db
	// duplicates the inferred edge and is merged. Result is deterministic (sorted).
	got := g.Dependencies("github.com/org/api")
	want := []string{"github.com/org/db", "worker"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Dependencies(api) = %#v, want %#v", got, want)
	}
}

func TestUnknownDependsOnIsError(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module github.com/org/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - typo-service\n")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	_, err = graph.Build(projects)
	if err == nil {
		t.Fatal("expected an error for unknown depends_on, got nil")
	}
	if !strings.Contains(err.Error(), "typo-service") {
		t.Errorf("error %q should name the unknown dependency", err)
	}
}

func TestCycleIsDetected(t *testing.T) {
	fsys := fstest.MapFS{
		"a/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/b\n")},
		"b/go.mod":        &fstest.MapFile{Data: []byte("module example.com/b\n")},
		"b/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/a\n")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	_, err = graph.Build(projects)
	if err == nil {
		t.Fatal("expected a cycle error, got nil")
	}
	if !strings.Contains(err.Error(), "cycle") {
		t.Errorf("error %q should mention the cycle", err)
	}
}

func TestInfersNodeAndPythonEdges(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json":      &fstest.MapFile{Data: []byte(`{"name":"@org/web","dependencies":{"@org/ui":"1.0.0","react":"^18"}}`)},
		"ui/package.json":       &fstest.MapFile{Data: []byte(`{"name":"@org/ui"}`)},
		"svc/pyproject.toml":    &fstest.MapFile{Data: []byte("[project]\nname = \"svc\"\ndependencies = [\"shared>=1.0\", \"requests\"]\n")},
		"shared/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"shared\"\n")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// Node: react (external) is dropped, @org/ui (in-repo) remains.
	if got, want := g.Dependencies("@org/web"), []string{"@org/ui"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Dependencies(@org/web) = %#v, want %#v", got, want)
	}
	// Python: requests (external) is dropped, shared (in-repo) remains.
	if got, want := g.Dependencies("svc"), []string{"shared"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Dependencies(svc) = %#v, want %#v", got, want)
	}
}
