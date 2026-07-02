package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"time"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// RunGraph reads the cached project manifest (scanning to populate it on a
// miss), builds their dependency graph, and writes it to out.
func RunGraph(logger *slog.Logger, fsys fs.FS, store project.ManifestStore, out io.Writer, asJSON bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	projects, err := project.LoadOrDiscover(store, fsys)
	if err != nil {
		return err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return err
	}
	logger.Info("built dependency graph", "nodes", len(g.Nodes()), "durationMs", time.Since(start).Milliseconds())

	if asJSON {
		return writeGraphJSON(out, g)
	}
	return writeGraphDOT(out, g)
}

func writeGraphDOT(out io.Writer, g *graph.Graph) error {
	var b strings.Builder
	b.WriteString("digraph utilitas {\n")
	for _, node := range g.Nodes() {
		deps := g.Dependencies(node)
		if len(deps) == 0 {
			fmt.Fprintf(&b, "  %q;\n", node)
			continue
		}
		for _, dep := range deps {
			fmt.Fprintf(&b, "  %q -> %q;\n", node, dep)
		}
	}
	b.WriteString("}\n")

	_, err := io.WriteString(out, b.String())
	return err
}

// edgeView and graphView are the JSON shape of the dependency graph.
type edgeView struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type graphView struct {
	Nodes []string   `json:"nodes"`
	Edges []edgeView `json:"edges"`
}

func writeGraphJSON(out io.Writer, g *graph.Graph) error {
	view := graphView{Nodes: g.Nodes(), Edges: []edgeView{}}
	for _, node := range g.Nodes() {
		for _, dep := range g.Dependencies(node) {
			view.Edges = append(view.Edges, edgeView{From: node, To: dep})
		}
	}

	encoded, err := json.MarshalIndent(view, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(encoded))
	return err
}
