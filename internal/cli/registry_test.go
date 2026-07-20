package cli_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ekkert/utilitas/internal/cli"
)

// TestNewRootCommandRegistersEveryCommand locks the set of subcommands the CLI
// exposes, so the self-registration wiring cannot silently drop one.
func TestNewRootCommandRegistersEveryCommand(t *testing.T) {
	want := []string{
		"affected", "bootstrap", "changelog", "check", "gen-docs", "graph", "list",
		"onboarding", "owners", "publish", "release", "run",
		"tag", "version",
	}

	registered := make(map[string]bool)
	for _, cmd := range cli.NewRootCommand().Commands() {
		registered[cmd.Name()] = true
	}

	for _, name := range want {
		assert.Truef(t, registered[name], "NewRootCommand() is missing the %q subcommand", name)
	}
}
