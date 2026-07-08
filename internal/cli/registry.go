package cli

import "github.com/spf13/cobra"

// commandFactory builds one subcommand bound to the shared app context.
type commandFactory func(*app) *cobra.Command

// registry collects the subcommand factories. Each command file registers its
// factory from an init function, so NewRootCommand assembles the CLI by iterating
// this list instead of naming every command.
var registry []commandFactory

// register adds a subcommand factory to the registry. Command files call it from
// an init function.
func register(factory commandFactory) {
	registry = append(registry, factory)
}
