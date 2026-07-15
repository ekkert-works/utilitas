package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/graphdetail"
	"github.com/spf13/cobra"
)

func init() { register(newGraphCommand) }

func newGraphCommand(a *app) *cobra.Command {
	var (
		graphFormat string
		graphJSON   bool
		graphAll    bool
	)
	graphCmd := &cobra.Command{
		Use:   "graph",
		Short: "Print the dependency graph as Graphviz DOT",
		RunE: func(cmd *cobra.Command, _ []string) error {
			logger := a.logger(cmd.ErrOrStderr())
			format := graphFormat
			if graphJSON {
				logger.Warn("the --json flag is deprecated, use --format=json")
				format = "json"
			}
			return RunGraph(logger, a.workspace(), cmd.OutOrStdout(), format, graphAll)
		},
	}
	graphCmd.Flags().StringVar(&graphFormat, "format", "dot", "output format: dot, json, or tree")
	graphCmd.Flags().BoolVar(&graphJSON, "json", false, "emit JSON")
	// --json predates --format; keep it working as a hidden alias. pflag's own
	// MarkDeprecated writes to stdout, which would corrupt piped JSON, so the
	// deprecation warning is logged to stderr in RunE instead.
	_ = graphCmd.Flags().MarkHidden("json")
	graphCmd.MarkFlagsMutuallyExclusive("json", "format")
	graphCmd.Flags().BoolVar(&graphAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	graphCmd.AddCommand(newGraphShowCommand(a))
	graphCmd.AddCommand(newGraphWhyCommand(a))
	return graphCmd
}

// RunGraph builds the dependency graph over the managed projects and writes it to
// out in the given format. By default only opted-in projects are managed;
// includeAll considers every discovered project.
func RunGraph(logger *slog.Logger, fsys fs.FS, out io.Writer, format string, includeAll bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	g, err := graphdetail.BuildGraph(fsys, includeAll)
	if err != nil {
		return err
	}
	logger.Info("built dependency graph", "nodes", len(g.Nodes()), "durationMs", time.Since(start).Milliseconds())

	switch format {
	case "dot":
		return writeGraphDOT(out, g)
	case "json":
		return writeGraphJSON(out, g)
	case "tree":
		return writeGraphTree(out, g)
	default:
		return fmt.Errorf("unknown graph format %q (want dot, json, or tree)", format)
	}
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

// writeGraphTree renders the graph as an indented tree, one root per project that
// nothing depends on, descending into each project's dependencies. A project
// reached by more than one path is expanded in full on each path.
func writeGraphTree(out io.Writer, g *graph.Graph) error {
	var b strings.Builder
	for _, root := range treeRoots(g) {
		b.WriteString(root + "\n")
		writeTreeChildren(&b, g, root, "")
	}
	_, err := io.WriteString(out, b.String())
	return err
}

// treeRoots returns the projects that nothing depends on, sorted, which are the
// entry points of the dependency tree.
func treeRoots(g *graph.Graph) []string {
	var roots []string
	for _, node := range g.Nodes() {
		if len(g.Dependents(node)) == 0 {
			roots = append(roots, node)
		}
	}
	sort.Strings(roots)
	return roots
}

// writeTreeChildren renders the dependencies of node, each drawn under prefix,
// the indentation carried down from the ancestors.
func writeTreeChildren(b *strings.Builder, g *graph.Graph, node, prefix string) {
	deps := g.Dependencies(node)
	for i, dep := range deps {
		connector, childIndent := "├── ", "│   "
		if i == len(deps)-1 {
			connector, childIndent = "└── ", "    "
		}
		b.WriteString(prefix + connector + dep + "\n")
		writeTreeChildren(b, g, dep, prefix+childIndent)
	}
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
