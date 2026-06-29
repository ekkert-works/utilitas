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

	var asJSON bool
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List discovered projects",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunList(os.DirFS(root), cmd.OutOrStdout(), asJSON)
		},
	}
	listCmd.Flags().BoolVar(&asJSON, "json", false, "emit JSON")

	rootCmd.AddCommand(listCmd)
	return rootCmd
}
