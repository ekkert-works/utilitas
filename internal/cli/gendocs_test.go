package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestGenDocsWritesMarkdownForEachCommand(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, cli.RunGenDocs(nil, cli.NewRootCommand(), dir))

	for _, name := range []string{"utilitas.md", "utilitas_list.md"} {
		content, err := os.ReadFile(filepath.Join(dir, name))
		require.NoErrorf(t, err, "expected generated doc %q", name)
		assert.NotEmptyf(t, content, "generated doc %q should not be empty", name)
	}
}

func TestGenDocsCreatesOutputDirectoryWhenMissing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "docs")

	require.NoError(t, cli.RunGenDocs(nil, cli.NewRootCommand(), dir))

	_, err := os.Stat(filepath.Join(dir, "utilitas.md"))
	require.NoError(t, err, "gen-docs should create the output directory and write into it")
}
