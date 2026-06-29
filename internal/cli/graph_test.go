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

func graphWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"api/go.mod": &fstest.MapFile{Data: []byte("module github.com/org/api\n\nrequire github.com/org/db v0.0.0\n")},
		"db/go.mod":  &fstest.MapFile{Data: []byte("module github.com/org/db\n")},
	}
}

func TestGraphDOTEmitsEdges(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunGraph(graphWorkspace(), &out, false); err != nil {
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
	if err := cli.RunGraph(graphWorkspace(), &out, true); err != nil {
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
