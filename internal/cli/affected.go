package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/spf13/cobra"
)

func init() { register(newAffectedCommand) }

func newAffectedCommand(a *app) *cobra.Command {
	var (
		affectedJSON        bool
		affectedAll         bool
		affectedFiles       []string
		affectedCommitted   bool
		affectedStaged      bool
		affectedUncommitted bool
		base                string
		to                  string
	)
	affectedCmd := &cobra.Command{
		Use:   "affected",
		Short: "List projects affected by changes since the base branch",
		RunE: func(cmd *cobra.Command, _ []string) error {
			changed, err := changedFiles(a.root, changeSourceFlags{files: affectedFiles, base: base, to: to, committed: affectedCommitted, staged: affectedStaged, uncommitted: affectedUncommitted}, cmd.InOrStdin())
			if err != nil {
				return err
			}
			return RunAffected(a.logger(cmd.ErrOrStderr()), a.workspace(), changed, cmd.OutOrStdout(), affectedJSON, affectedAll)
		},
	}
	affectedCmd.Flags().BoolVar(&affectedJSON, "json", false, "emit JSON")
	affectedCmd.Flags().BoolVar(&affectedAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	affectedCmd.Flags().StringSliceVar(&affectedFiles, "files", nil, "use this explicit list of changed files instead of a git diff (repeat or comma-separate; - reads newline-separated paths from stdin)")
	affectedCmd.Flags().StringVar(&base, "base", "", "base branch to compare against (default: the repository's main or master)")
	affectedCmd.Flags().StringVar(&to, "to", "", "compare up to this ref instead of the working tree (a commit-to-commit diff)")
	affectedCmd.Flags().BoolVar(&affectedCommitted, "committed", false, "scope to changes committed on the branch (merge-base to HEAD), ignoring the working tree")
	affectedCmd.Flags().BoolVar(&affectedStaged, "staged", false, "scope to changes staged in the index (compared against HEAD)")
	affectedCmd.Flags().BoolVar(&affectedUncommitted, "uncommitted", false, "scope to uncommitted changes in the working tree (compared against HEAD)")
	return affectedCmd
}

// RunAffected discovers the managed projects, builds their graph, and writes the
// projects reached by the given changed files to out. By default only opted-in
// projects are managed; includeAll considers every discovered project.
func RunAffected(logger *slog.Logger, fsys fs.FS, changedFiles []string, out io.Writer, asJSON, includeAll bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	projects, err := managedProjects(fsys, includeAll)
	if err != nil {
		return err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return err
	}
	globalDependencies, err := project.ReadGlobalDependencies(fsys)
	if err != nil {
		return err
	}

	names := affected.Affected(projects, g, changedFiles, globalDependencies)
	logger.Info("computed affected projects", "affected", len(names), "changed", len(changedFiles), "durationMs", time.Since(start).Milliseconds())
	if asJSON {
		return writeNamesJSON(out, names)
	}
	return writeNamesText(out, names)
}

func writeNamesText(out io.Writer, names []string) error {
	for _, name := range names {
		if _, err := fmt.Fprintln(out, name); err != nil {
			return err
		}
	}
	return nil
}

func writeNamesJSON(out io.Writer, names []string) error {
	if names == nil {
		names = []string{}
	}
	encoded, err := json.MarshalIndent(names, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(encoded))
	return err
}
