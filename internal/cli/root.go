package cli

import (
	"os"

	"github.com/spf13/cobra"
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

	rootCmd.AddCommand(listCmd, graphCmd)
	return rootCmd
}
