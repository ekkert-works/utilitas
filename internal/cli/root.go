package cli

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/ekkert/utilitas/internal/adapters/git"
)

// NewRootCommand builds the utilitas CLI.
func NewRootCommand() *cobra.Command {
	var root string

	rootCmd := &cobra.Command{
		Use:          "utilitas",
		Short:        "Monorepo management tool",
		SilenceUsage: true,
	}
	rootCmd.PersistentFlags().StringVar(&root, "root", ".", "workspace root directory")

	var listJSON bool
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List discovered projects",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunList(os.DirFS(root), cmd.OutOrStdout(), listJSON)
		},
	}
	listCmd.Flags().BoolVar(&listJSON, "json", false, "emit JSON")

	var graphJSON bool
	graphCmd := &cobra.Command{
		Use:   "graph",
		Short: "Print the dependency graph as Graphviz DOT",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunGraph(os.DirFS(root), cmd.OutOrStdout(), graphJSON)
		},
	}
	graphCmd.Flags().BoolVar(&graphJSON, "json", false, "emit JSON")

	var (
		affectedJSON bool
		base         string
		since        string
	)
	affectedCmd := &cobra.Command{
		Use:   "affected",
		Short: "List projects affected by changes since the base branch",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ref := base
			if since != "" {
				ref = since
			}
			changed, err := git.ChangedFiles(root, ref)
			if err != nil {
				return err
			}
			return RunAffected(os.DirFS(root), changed, cmd.OutOrStdout(), affectedJSON)
		},
	}
	affectedCmd.Flags().BoolVar(&affectedJSON, "json", false, "emit JSON")
	affectedCmd.Flags().StringVar(&base, "base", "main", "base branch to compare against")
	affectedCmd.Flags().StringVar(&since, "since", "", "compare against this ref instead of the base branch")

	rootCmd.AddCommand(listCmd, graphCmd, affectedCmd)
	return rootCmd
}
