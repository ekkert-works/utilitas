package cli_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestGraphLogsSummary(t *testing.T) {
	var logs, out bytes.Buffer
	require.NoError(t, cli.RunGraph(infoLogger(&logs), graphWorkspace(), &out, "dot", true))
	assert.Contains(t, logs.String(), "built dependency graph", "missing the graph summary log")
	assert.Contains(t, logs.String(), "nodes=", "summary should carry the node count")
}

func graphWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"api/go.mod": &fstest.MapFile{Data: []byte("module github.com/org/api\n\nrequire github.com/org/db v0.0.0\n")},
		"db/go.mod":  &fstest.MapFile{Data: []byte("module github.com/org/db\n")},
	}
}

// graphMixedWorkspace makes api opt in and depend on the unconfigured db, so the
// db node and the edge to it appear only under --all.
func graphMixedWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module github.com/org/api\n\nrequire github.com/org/db v0.0.0\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
		"db/go.mod":         &fstest.MapFile{Data: []byte("module github.com/org/db\n")},
	}
}

// graphChainWorkspace makes web depend on api and api on db, with short names so
// the rendered tree reads clearly.
func graphChainWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"web/go.mod":        &fstest.MapFile{Data: []byte("module example.com/web\n\nrequire example.com/api v0.0.0\n")},
		"web/utilitas.yaml": &fstest.MapFile{Data: []byte("name: web\n")},
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n\nrequire example.com/db v0.0.0\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
		"db/go.mod":         &fstest.MapFile{Data: []byte("module example.com/db\n")},
		"db/utilitas.yaml":  &fstest.MapFile{Data: []byte("name: db\n")},
	}
}

func TestGraphTreeRendersChainAsNestedTree(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunGraph(nil, graphChainWorkspace(), &out, "tree", false))

	want := "web\n└── api\n    └── db\n"
	assert.Equal(t, want, out.String())
}

// graphTwoRootWorkspace has two independent roots whose names (web, api) are the
// reverse of their discovery order (a-svc, z-svc), so a correct render proves the
// roots are sorted by name rather than left in discovery order.
func graphTwoRootWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"a-svc/go.mod":        &fstest.MapFile{Data: []byte("module example.com/asvc\n\nrequire example.com/lib-one v0.0.0\n")},
		"a-svc/utilitas.yaml": &fstest.MapFile{Data: []byte("name: web\n")},
		"z-svc/go.mod":        &fstest.MapFile{Data: []byte("module example.com/zsvc\n\nrequire example.com/lib-two v0.0.0\n")},
		"z-svc/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
		"liba/go.mod":         &fstest.MapFile{Data: []byte("module example.com/lib-one\n")},
		"liba/utilitas.yaml":  &fstest.MapFile{Data: []byte("name: lib1\n")},
		"libb/go.mod":         &fstest.MapFile{Data: []byte("module example.com/lib-two\n")},
		"libb/utilitas.yaml":  &fstest.MapFile{Data: []byte("name: lib2\n")},
	}
}

func TestGraphTreeRootsAtProjectsWithNoDependents(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunGraph(nil, graphTwoRootWorkspace(), &out, "tree", false))

	want := "api\n└── lib2\nweb\n└── lib1\n"
	assert.Equal(t, want, out.String())
}

// graphDiamondWorkspace makes web depend on both api and worker, each of which
// depends on db, which depends on base. The db subtree is reached by two paths.
func graphDiamondWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"web/go.mod":         &fstest.MapFile{Data: []byte("module example.com/web\n\nrequire example.com/api v0.0.0\nrequire example.com/worker v0.0.0\n")},
		"web/utilitas.yaml":  &fstest.MapFile{Data: []byte("name: web\n")},
		"api/go.mod":         &fstest.MapFile{Data: []byte("module example.com/api\n\nrequire example.com/db v0.0.0\n")},
		"api/utilitas.yaml":  &fstest.MapFile{Data: []byte("name: api\n")},
		"work/go.mod":        &fstest.MapFile{Data: []byte("module example.com/worker\n\nrequire example.com/db v0.0.0\n")},
		"work/utilitas.yaml": &fstest.MapFile{Data: []byte("name: worker\n")},
		"db/go.mod":          &fstest.MapFile{Data: []byte("module example.com/db\n\nrequire example.com/base v0.0.0\n")},
		"db/utilitas.yaml":   &fstest.MapFile{Data: []byte("name: db\n")},
		"base/go.mod":        &fstest.MapFile{Data: []byte("module example.com/base\n")},
		"base/utilitas.yaml": &fstest.MapFile{Data: []byte("name: base\n")},
	}
}

func TestGraphTreeRepeatsSharedSubtree(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunGraph(nil, graphDiamondWorkspace(), &out, "tree", false))

	want := "web\n├── api\n│   └── db\n│       └── base\n└── worker\n    └── db\n        └── base\n"
	assert.Equal(t, want, out.String())
}

func TestGraphUnknownFormatReturnsError(t *testing.T) {
	var out bytes.Buffer
	err := cli.RunGraph(nil, graphChainWorkspace(), &out, "bogus", false)
	require.Error(t, err, "an unknown format should error")
	assert.ErrorContains(t, err, "bogus", "error should name the unknown format")
}

func TestGraphTreeEmptyWorkspaceRendersNothing(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunGraph(nil, fstest.MapFS{}, &out, "tree", false))

	assert.Empty(t, out.String(), "an empty workspace should render nothing")
}

func TestGraphDefaultsToConfiguredProjectsOnly(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunGraph(nil, graphMixedWorkspace(), &out, "dot", false))

	dot := out.String()
	assert.Contains(t, dot, `"api"`, "configured project api should be a node")
	assert.NotContains(t, dot, "github.com/org/db", "unconfigured project db should be omitted by default")
}

func TestGraphAllIncludesUnconfiguredProjects(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunGraph(nil, graphMixedWorkspace(), &out, "dot", true))

	dot := out.String()
	assert.Contains(t, dot, `"api" -> "github.com/org/db"`, "--all should include the edge to unconfigured db")
}

func TestGraphDOTEmitsEdges(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunGraph(nil, graphWorkspace(), &out, "dot", true))

	dot := out.String()
	assert.Contains(t, dot, "digraph", "DOT output should have a digraph header")
	assert.Contains(t, dot, `"github.com/org/api" -> "github.com/org/db"`, "DOT output should have the api->db edge")
}

func TestGraphJSONEmitsNodesAndEdges(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunGraph(nil, graphWorkspace(), &out, "json", true))

	var got struct {
		Nodes []string `json:"nodes"`
		Edges []struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"edges"`
	}
	require.NoErrorf(t, json.Unmarshal(out.Bytes(), &got), "output is not valid JSON\n%s", out.String())

	assert.Contains(t, got.Nodes, "github.com/org/api", "nodes should include api")
	assert.Contains(t, got.Nodes, "github.com/org/db", "nodes should include db")
	require.Len(t, got.Edges, 1)
	assert.Equal(t, "github.com/org/api", got.Edges[0].From)
	assert.Equal(t, "github.com/org/db", got.Edges[0].To)
}
