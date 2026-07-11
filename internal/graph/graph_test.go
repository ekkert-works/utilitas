package graph_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.NoError(t, err)
	g, err := graph.Build(projects)
	require.NoError(t, err)

	// The require on an external module is dropped; only the in-repo edge remains.
	deps := g.Dependencies("github.com/org/repo/api")
	want := []string{"github.com/org/repo/db"}
	assert.Equal(t, want, deps)
}

func TestExplicitDependsOnAugmentsInferredEdges(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod":            &fstest.MapFile{Data: []byte("module github.com/org/api\n\nrequire github.com/org/db v0.0.0\n")},
		"api/utilitas.yaml":     &fstest.MapFile{Data: []byte("depends_on:\n  - worker\n  - github.com/org/db\n")},
		"db/go.mod":             &fstest.MapFile{Data: []byte("module github.com/org/db\n")},
		"worker/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"worker\"\n")},
	}

	projects, err := project.Discover(fsys)
	require.NoError(t, err)
	g, err := graph.Build(projects)
	require.NoError(t, err)

	// worker is added (cross-language, not inferable); the explicit github.com/org/db
	// duplicates the inferred edge and is merged. Result is deterministic (sorted).
	got := g.Dependencies("github.com/org/api")
	want := []string{"github.com/org/db", "worker"}
	assert.Equal(t, want, got)
}

func TestUnknownDependsOnIsError(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module github.com/org/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - typo-service\n")},
	}

	projects, err := project.Discover(fsys)
	require.NoError(t, err)
	_, err = graph.Build(projects)
	require.Error(t, err, "unknown depends_on should be an error")
	assert.ErrorContains(t, err, "typo-service", "error should name the unknown dependency")
}

func TestCycleIsDetected(t *testing.T) {
	fsys := fstest.MapFS{
		"a/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/b\n")},
		"b/go.mod":        &fstest.MapFile{Data: []byte("module example.com/b\n")},
		"b/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/a\n")},
	}
	projects, err := project.Discover(fsys)
	require.NoError(t, err)
	_, err = graph.Build(projects)
	require.Error(t, err, "a cycle should be an error")
	assert.ErrorContains(t, err, "cycle", "error should mention the cycle")
}

func TestInfersNodeAndPythonEdges(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json":      &fstest.MapFile{Data: []byte(`{"name":"@org/web","dependencies":{"@org/ui":"1.0.0","react":"^18"}}`)},
		"ui/package.json":       &fstest.MapFile{Data: []byte(`{"name":"@org/ui"}`)},
		"svc/pyproject.toml":    &fstest.MapFile{Data: []byte("[project]\nname = \"svc\"\ndependencies = [\"shared>=1.0\", \"requests\"]\n")},
		"shared/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"shared\"\n")},
	}

	projects, err := project.Discover(fsys)
	require.NoError(t, err)
	g, err := graph.Build(projects)
	require.NoError(t, err)

	// Node: react (external) is dropped, @org/ui (in-repo) remains.
	assert.Equal(t, []string{"@org/ui"}, g.Dependencies("@org/web"))
	// Python: requests (external) is dropped, shared (in-repo) remains.
	assert.Equal(t, []string{"shared"}, g.Dependencies("svc"))
}
