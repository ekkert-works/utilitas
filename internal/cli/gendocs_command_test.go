package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestGenDocsCommandWritesDocsToDir(t *testing.T) {
	dir := t.TempDir()

	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"gen-docs", "--dir", dir})
	require.NoErrorf(t, cmd.Execute(), "gen-docs command\nstderr:\n%s", stderr.String())

	_, err := os.Stat(filepath.Join(dir, "utilitas.md"))
	assert.NoError(t, err, "gen-docs should write the docs into --dir")
}

func TestGenDocsCommandIsHidden(t *testing.T) {
	for _, cmd := range cli.NewRootCommand().Commands() {
		if cmd.Name() == "gen-docs" {
			assert.True(t, cmd.Hidden, "gen-docs should be a hidden maintenance command")
			return
		}
	}
	t.Fatal("gen-docs command is not registered")
}
