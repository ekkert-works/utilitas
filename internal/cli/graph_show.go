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

	"github.com/ekkert/utilitas/internal/graphdetail"
	"github.com/spf13/cobra"
)

func newGraphShowCommand(a *app) *cobra.Command {
	var (
		showFormat string
		showAll    bool
	)
	showCmd := &cobra.Command{
		Use:   "show <project>",
		Short: "Show a single project's facts and dependency relationships",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return RunGraphShow(a.logger(cmd.ErrOrStderr()), a.workspace(), cmd.OutOrStdout(), args[0], showFormat, showAll)
		},
	}
	showCmd.Flags().StringVar(&showFormat, "format", "text", "output format: text or json")
	showCmd.Flags().BoolVar(&showAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	return showCmd
}

// RunGraphShow resolves the named project's facts and dependency relationships and
// writes them to out in the given format.
func RunGraphShow(logger *slog.Logger, fsys fs.FS, out io.Writer, name, format string, includeAll bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	detail, err := graphdetail.ShowProject(fsys, name, includeAll)
	if err != nil {
		return err
	}
	logger.Info("showed project", "project", name, "durationMs", time.Since(start).Milliseconds())

	switch format {
	case "text":
		return writeShowText(out, detail)
	case "json":
		return writeShowJSON(out, detail)
	default:
		return fmt.Errorf("unknown format %q (want text or json)", format)
	}
}

func writeShowText(out io.Writer, detail graphdetail.ProjectDetail) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", detail.Name)
	fmt.Fprintf(&b, "language: %s\n", detail.Language)
	fmt.Fprintf(&b, "root: %s\n", detail.Root)
	b.WriteString("tasks:\n")
	for _, task := range sortedKeys(detail.Tasks) {
		fmt.Fprintf(&b, "  %s: %s\n", task, detail.Tasks[task])
	}
	fmt.Fprintf(&b, "dependencies: %s\n", joinOrNone(detail.Dependencies))
	fmt.Fprintf(&b, "transitive dependencies: %s\n", joinOrNone(detail.TransitiveDependencies))
	fmt.Fprintf(&b, "dependents: %s\n", joinOrNone(detail.Dependents))
	fmt.Fprintf(&b, "transitive dependents: %s\n", joinOrNone(detail.TransitiveDependents))

	_, err := io.WriteString(out, b.String())
	return err
}

// joinOrNone renders a list as a comma-separated string, or "(none)" when empty.
func joinOrNone(names []string) string {
	if len(names) == 0 {
		return "(none)"
	}
	return strings.Join(names, ", ")
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// showView is the JSON shape of a project's introspection result.
type showView struct {
	Name                   string            `json:"name"`
	Language               string            `json:"language"`
	Root                   string            `json:"root"`
	Tasks                  map[string]string `json:"tasks"`
	Dependencies           []string          `json:"dependencies"`
	TransitiveDependencies []string          `json:"transitiveDependencies"`
	Dependents             []string          `json:"dependents"`
	TransitiveDependents   []string          `json:"transitiveDependents"`
}

func writeShowJSON(out io.Writer, detail graphdetail.ProjectDetail) error {
	view := showView{
		Name:                   detail.Name,
		Language:               string(detail.Language),
		Root:                   detail.Root,
		Tasks:                  detail.Tasks,
		Dependencies:           orEmpty(detail.Dependencies),
		TransitiveDependencies: orEmpty(detail.TransitiveDependencies),
		Dependents:             orEmpty(detail.Dependents),
		TransitiveDependents:   orEmpty(detail.TransitiveDependents),
	}
	encoded, err := json.MarshalIndent(view, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(encoded))
	return err
}

// orEmpty replaces a nil slice with an empty one, so JSON renders [] not null.
func orEmpty(names []string) []string {
	if names == nil {
		return []string{}
	}
	return names
}
