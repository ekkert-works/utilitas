package graph_test

import (
	"reflect"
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
