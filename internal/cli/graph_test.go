package cli_test

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestGraphLogsSummary(t *testing.T) {
	var logs, out bytes.Buffer
	if err := cli.RunGraph(infoLogger(&logs), graphWorkspace(), &out, "dot", true); err != nil {
		t.Fatalf("RunGraph: %v", err)
	}
	if !strings.Contains(logs.String(), "built dependency graph") || !strings.Contains(logs.String(), "nodes=") {
		t.Errorf("missing the graph summary log\n%s", logs.String())
	}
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
	if err := cli.RunGraph(nil, graphChainWorkspace(), &out, "tree", false); err != nil {
		t.Fatalf("RunGraph: %v", err)
	}

	want := "web\n└── api\n    └── db\n"
	if out.String() != want {
		t.Errorf("tree output:\n%q\nwant:\n%q", out.String(), want)
	}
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
	if err := cli.RunGraph(nil, graphTwoRootWorkspace(), &out, "tree", false); err != nil {
		t.Fatalf("RunGraph: %v", err)
	}

	want := "api\n└── lib2\nweb\n└── lib1\n"
	if out.String() != want {
		t.Errorf("tree output:\n%q\nwant:\n%q", out.String(), want)
	}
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
	if err := cli.RunGraph(nil, graphDiamondWorkspace(), &out, "tree", false); err != nil {
		t.Fatalf("RunGraph: %v", err)
	}

	want := "web\n├── api\n│   └── db\n│       └── base\n└── worker\n    └── db\n        └── base\n"
	if out.String() != want {
		t.Errorf("tree output:\n%q\nwant:\n%q", out.String(), want)
	}
}

func TestGraphUnknownFormatReturnsError(t *testing.T) {
	var out bytes.Buffer
	err := cli.RunGraph(nil, graphChainWorkspace(), &out, "bogus", false)
	if err == nil {
		t.Fatalf("RunGraph with unknown format: got nil error, want an error")
	}
	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("error %q should name the unknown format", err)
	}
}

func TestGraphTreeEmptyWorkspaceRendersNothing(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunGraph(nil, fstest.MapFS{}, &out, "tree", false); err != nil {
		t.Fatalf("RunGraph: %v", err)
	}

	if out.String() != "" {
		t.Errorf("tree output = %q, want empty", out.String())
	}
}

func TestGraphDefaultsToConfiguredProjectsOnly(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunGraph(nil, graphMixedWorkspace(), &out, "dot", false); err != nil {
		t.Fatalf("RunGraph: %v", err)
	}

	dot := out.String()
	if !strings.Contains(dot, `"api"`) {
		t.Errorf("configured project api should be a node\n%s", dot)
	}
	if strings.Contains(dot, "github.com/org/db") {
		t.Errorf("unconfigured project db should be omitted by default\n%s", dot)
	}
}

func TestGraphAllIncludesUnconfiguredProjects(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunGraph(nil, graphMixedWorkspace(), &out, "dot", true); err != nil {
		t.Fatalf("RunGraph: %v", err)
	}

	dot := out.String()
	if want := `"api" -> "github.com/org/db"`; !strings.Contains(dot, want) {
		t.Errorf("--all should include the edge to unconfigured db %q\n%s", want, dot)
	}
}

func TestGraphDOTEmitsEdges(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunGraph(nil, graphWorkspace(), &out, "dot", true); err != nil {
		t.Fatalf("RunGraph: %v", err)
	}

	dot := out.String()
	if !strings.Contains(dot, "digraph") {
		t.Errorf("DOT output missing digraph header\n%s", dot)
	}
	if want := `"github.com/org/api" -> "github.com/org/db"`; !strings.Contains(dot, want) {
		t.Errorf("DOT output missing edge %q\n%s", want, dot)
	}
}

func TestGraphJSONEmitsNodesAndEdges(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunGraph(nil, graphWorkspace(), &out, "json", true); err != nil {
		t.Fatalf("RunGraph: %v", err)
	}

	var got struct {
		Nodes []string `json:"nodes"`
		Edges []struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"edges"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, out.String())
	}

	if !slices.Contains(got.Nodes, "github.com/org/api") || !slices.Contains(got.Nodes, "github.com/org/db") {
		t.Errorf("nodes = %v, want both api and db", got.Nodes)
	}
	if len(got.Edges) != 1 || got.Edges[0].From != "github.com/org/api" || got.Edges[0].To != "github.com/org/db" {
		t.Errorf("edges = %+v, want one api->db edge", got.Edges)
	}
}
