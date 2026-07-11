package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestPublishCommandRegistersFlags(t *testing.T) {
	cmd := subcommand(t, "publish")
	for _, name := range []string{"write", "include-unconfigured"} {
		assert.NotNilf(t, cmd.Flags().Lookup(name), "publish command is missing the --%s flag", name)
	}
}

// installFakeNpm puts a fake `npm` on PATH that records its arguments into a file
// in its own working directory, so a command test can confirm npm ran in the
// project directory without a real registry.
func installFakeNpm(t *testing.T, code int) {
	t.Helper()
	binDir := t.TempDir()
	script := "#!/bin/sh\necho \"$@\" > npm-ran\nexit " + strconv.Itoa(code) + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(binDir, "npm"), []byte(script), 0o755))
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestPublishCommandWritePublishesNodeProjectThroughNpm(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "web"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "web", "package.json"), []byte(`{"name":"@org/web","version":"1.0.0"}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "web", "utilitas.yaml"), []byte("version: 1.0.0\n"), 0o644))

	installFakeNpm(t, 0)
	t.Chdir(dir) // the command shells out relative to the workspace root, like run

	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"publish", "--write"})
	require.NoErrorf(t, cmd.Execute(), "publish --write\nstderr:\n%s", stderr.String())

	ran, err := os.ReadFile(filepath.Join(dir, "web", "npm-ran"))
	require.NoError(t, err, "npm publish did not run in the project directory")
	assert.Equal(t, "publish", strings.TrimSpace(string(ran)), "npm args")
	assert.Contains(t, stdout.String(), "published @org/web@1.0.0", "command should report the publish")
}
