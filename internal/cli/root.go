package cli

import "github.com/spf13/cobra"

// NewRootCommand builds the utilitas CLI. It binds the persistent flags into the
// shared app context and adds every command that registered itself.
func NewRootCommand() *cobra.Command {
	a := &app{}

	rootCmd := &cobra.Command{
		Use:          "utilitas",
		Short:        "Monorepo management tool",
		SilenceUsage: true,
	}
	rootCmd.PersistentFlags().StringVar(&a.root, "root", ".", "workspace root directory")
	rootCmd.PersistentFlags().StringVar(&a.logLevel, "log-level", "warn", "telemetry log level on stderr: debug, info, warn, error")

	for _, factory := range registry {
		rootCmd.AddCommand(factory(a))
	}
	return rootCmd
}
