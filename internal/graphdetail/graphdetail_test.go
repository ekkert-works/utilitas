package graphdetail_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/graphdetail"
	"github.com/ekkert/utilitas/internal/project"
)

// affectedWorkspace is the db <- api <- web chain: api requires db and web
// requires api.
func affectedWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"db/go.mod":  &fstest.MapFile{Data: []byte("module example.com/db\n")},
		"api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n\nrequire example.com/db v0.0.0\n")},
		"web/go.mod": &fstest.MapFile{Data: []byte("module example.com/web\n\nrequire example.com/api v0.0.0\n")},
	}
}

// introspectWorkspace lays down the Go chain frontend → web → api → db → util,
// every project opted in. api sits in the middle so it has both transitive
// dependencies (db, util) and transitive dependents (web, frontend).
func introspectWorkspace() fstest.MapFS {
	goModule := func(module, requires string) *fstest.MapFile {
		body := "module " + module + "\n"
		if requires != "" {
			body += "\nrequire " + requires + " v0.0.0\n"
		}
		return &fstest.MapFile{Data: []byte(body)}
	}
	config := func(name string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("name: " + name + "\n")}
	}
	return fstest.MapFS{
		"util/go.mod":            goModule("example.com/util", ""),
		"util/utilitas.yaml":     config("util"),
		"db/go.mod":              goModule("example.com/db", "example.com/util"),
		"db/utilitas.yaml":       config("db"),
		"api/go.mod":             goModule("example.com/api", "example.com/db"),
		"api/utilitas.yaml":      config("api"),
		"web/go.mod":             goModule("example.com/web", "example.com/api"),
		"web/utilitas.yaml":      config("web"),
		"frontend/go.mod":        goModule("example.com/frontend", "example.com/web"),
		"frontend/utilitas.yaml": config("frontend"),
	}
}

// TestBuildGraphReturnsProjectsAndEdges checks that the graph over the
// db <- api <- web chain carries every project as a node and each in-repo
// dependency as an edge.
func TestBuildGraphReturnsProjectsAndEdges(t *testing.T) {
	g, err := graphdetail.BuildGraph(affectedWorkspace(), true)
	require.NoError(t, err)

	for _, want := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		assert.Containsf(t, g.Nodes(), want, "nodes should include %q", want)
	}
	assert.Contains(t, g.Dependencies("example.com/api"), "example.com/db", "api should depend on db")
	assert.Contains(t, g.Dependencies("example.com/web"), "example.com/api", "web should depend on api")
}

func TestShowProjectReturnsFacts(t *testing.T) {
	detail, err := graphdetail.ShowProject(introspectWorkspace(), "api", true)
	require.NoError(t, err)

	assert.Equal(t, "api", detail.Name)
	assert.Equal(t, project.Go, detail.Language)
	assert.Equal(t, "api", detail.Root)
	assert.Equal(t, map[string]string{"build": "go build ./...", "test": "go test ./..."}, detail.Tasks)
}

func TestShowProjectReturnsDependencyLists(t *testing.T) {
	detail, err := graphdetail.ShowProject(introspectWorkspace(), "api", true)
	require.NoError(t, err)

	// api → db → util downward, frontend → web → api upward.
	assert.Equal(t, []string{"db"}, detail.Dependencies)
	assert.Equal(t, []string{"db", "util"}, detail.TransitiveDependencies)
	assert.Equal(t, []string{"web"}, detail.Dependents)
	assert.Equal(t, []string{"frontend", "web"}, detail.TransitiveDependents)
}

func TestShowProjectErrorsOnUnknownProject(t *testing.T) {
	_, err := graphdetail.ShowProject(introspectWorkspace(), "nope", true)

	require.Error(t, err)
	assert.ErrorContains(t, err, "nope", "error should name the unknown project")
}

func TestWhyPathReturnsTheDependencyPath(t *testing.T) {
	result, err := graphdetail.WhyPath(introspectWorkspace(), "frontend", "db", true)
	require.NoError(t, err)

	assert.Equal(t, []string{"frontend", "web", "api", "db"}, result.Path)
}

func TestWhyPathFlagsTheReverseRelationship(t *testing.T) {
	// db does not depend on frontend, but frontend transitively depends on db.
	result, err := graphdetail.WhyPath(introspectWorkspace(), "db", "frontend", true)
	require.NoError(t, err)

	assert.Nil(t, result.Path, "there is no forward path from db to frontend")
	assert.True(t, result.ReverseExists, "frontend depends on db, so the reverse holds")
}

func TestWhyPathErrorsOnUnknownProject(t *testing.T) {
	_, fromErr := graphdetail.WhyPath(introspectWorkspace(), "nope", "db", true)
	require.Error(t, fromErr)
	assert.ErrorContains(t, fromErr, "nope", "error should name the unknown source")

	_, toErr := graphdetail.WhyPath(introspectWorkspace(), "db", "nope", true)
	require.Error(t, toErr)
	assert.ErrorContains(t, toErr, "nope", "error should name the unknown target")
}
