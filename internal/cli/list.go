// Package cli is the command-line adapter for utilitas.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"text/tabwriter"
	"time"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/spf13/cobra"
)

func init() { register(newListCommand) }

func newListCommand(a *app) *cobra.Command {
	var (
		listJSON bool
		listAll  bool
	)
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List the projects utilitas manages",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunList(a.logger(cmd.ErrOrStderr()), a.workspace(), cmd.OutOrStdout(), listJSON, listAll)
		},
	}
	listCmd.Flags().BoolVar(&listJSON, "json", false, "emit JSON")
	listCmd.Flags().BoolVar(&listAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	return listCmd
}

// RunList lists the projects utilitas manages and writes them to out. By default
// that is the opted-in projects; includeAll lists every discovered project.
func RunList(logger *slog.Logger, fsys fs.FS, out io.Writer, asJSON, includeAll bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	projects, err := usecases.ListProjects(fsys, includeAll)
	if err != nil {
		return err
	}
	logger.Info("listed projects", "count", len(projects), "durationMs", time.Since(start).Milliseconds())

	if asJSON {
		return writeProjectsJSON(out, projects)
	}
	return writeProjectsText(out, projects)
}

// projectView is the JSON shape of a project, owned by the CLI adapter.
type projectView struct {
	Name     string `json:"name"`
	Language string `json:"language"`
	Root     string `json:"root"`
	Version  string `json:"version,omitempty"`
}

func viewOf(p project.Project) projectView {
	return projectView{
		Name:     p.Name,
		Language: string(p.Language),
		Root:     p.Root,
		Version:  p.Version,
	}
}

func writeProjectsJSON(out io.Writer, projects []project.Project) error {
	views := make([]projectView, len(projects))
	for i, p := range projects {
		views[i] = viewOf(p)
	}

	encoded, err := json.MarshalIndent(views, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(encoded))
	return err
}

func writeProjectsText(out io.Writer, projects []project.Project) error {
	writer := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "NAME\tLANGUAGE\tROOT")
	for _, p := range projects {
		fmt.Fprintf(writer, "%s\t%s\t%s\n", p.Name, p.Language, p.Root)
	}
	return writer.Flush()
}
