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
	"github.com/ekkert/utilitas/internal/version"
	"github.com/spf13/cobra"
)

func init() { register(newVersionCommand) }

func newVersionCommand(a *app) *cobra.Command {
	var (
		versionJSON  bool
		versionAll   bool
		versionWrite bool
		versionBase  string
	)
	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Print the planned version changes from conventional commits",
		RunE: func(cmd *cobra.Command, _ []string) error {
			mode, err := project.ReadVersioningMode(a.workspace())
			if err != nil {
				return err
			}
			commits, opts, err := resolveRelease(a.root, versionBase, mode, versionAll)
			if err != nil {
				return err
			}
			var writeConfig func(path, content string) error
			if versionWrite {
				writeConfig = a.writeFile
			}
			return RunVersion(a.logger(cmd.ErrOrStderr()), a.workspace(), commits, cmd.OutOrStdout(), versionJSON, versionAll, writeConfig, opts...)
		},
	}
	versionCmd.Flags().BoolVar(&versionJSON, "json", false, "emit JSON")
	versionCmd.Flags().BoolVar(&versionAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	versionCmd.Flags().BoolVar(&versionWrite, "write", false, "write the computed version back to each released project's utilitas.yaml")
	versionCmd.Flags().StringVar(&versionBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	return versionCmd
}

// RunVersion writes the version plan implied by the given commits for the managed
// projects to out. By default only opted-in projects are managed; includeAll
// considers every discovered project. When writeConfig is non-nil, each released
// project's Next version is persisted through it to that project's utilitas.yaml.
func RunVersion(logger *slog.Logger, fsys fs.FS, commits []version.Commit, out io.Writer, asJSON, includeAll bool, writeConfig func(path, content string) error, opts ...usecases.ReleaseOption) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	entries, err := usecases.PlanVersions(fsys, commits, includeAll, opts...)
	if err != nil {
		return err
	}
	logger.Info("planned version changes", "entries", len(entries), "durationMs", time.Since(start).Milliseconds())

	if writeConfig != nil {
		written, err := usecases.ApplyVersions(fsys, entries, writeConfig)
		if err != nil {
			return err
		}
		logger.Info("wrote versions", "files", written, "durationMs", time.Since(start).Milliseconds())
	}

	if asJSON {
		return writeVersionJSON(out, entries)
	}
	return writeVersionText(out, entries)
}

func writeVersionText(out io.Writer, entries []version.PlanEntry) error {
	writer := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "PROJECT\tBUMP\tCURRENT\tNEXT")
	for _, e := range entries {
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\n", e.Project.Name, e.Bump, e.Current, e.Next)
	}
	return writer.Flush()
}

// versionView is the JSON shape of a planned version change.
type versionView struct {
	Name    string `json:"name"`
	Bump    string `json:"bump"`
	Current string `json:"current"`
	Next    string `json:"next"`
}

func writeVersionJSON(out io.Writer, entries []version.PlanEntry) error {
	views := make([]versionView, len(entries))
	for i, e := range entries {
		views[i] = versionView{Name: e.Project.Name, Bump: e.Bump.String(), Current: e.Current, Next: e.Next}
	}

	encoded, err := json.MarshalIndent(views, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(encoded))
	return err
}
