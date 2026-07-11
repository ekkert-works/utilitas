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

// TestChangelogCommandUsesEachProjectsOwnBaseline drives the changelog command in
// the default independent mode. alpha was tagged before its feat, so its section
// lists that feat from its own range; beta only saw the scaffold chore, so it is
// not released and gets no changelog.
func TestChangelogCommandUsesEachProjectsOwnBaseline(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "alpha/utilitas.yaml", "version: 1.0.0\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/utilitas.yaml", "version: 1.0.0\n")
	commitAll(t, dir, "chore: scaffold")
	runGit(t, dir, "tag", "-a", "example.com/alpha@1.0.0", "-m", "Release alpha 1.0.0")

	writeRepoFile(t, dir, "alpha/feature.go", "package alpha\n")
	commitAll(t, dir, "feat: alpha feature")

	runChangelogCommand(t, dir)

	alpha := readRepoFile(t, dir, "alpha/CHANGELOG.md")
	assert.Contains(t, alpha, "## 1.1.0", "alpha/CHANGELOG.md should have a 1.1.0 section")
	assert.Contains(t, alpha, "alpha feature", "alpha/CHANGELOG.md should list the feat")
	assert.NoFileExists(t, filepath.Join(dir, "beta", "CHANGELOG.md"), "beta/CHANGELOG.md should not exist; beta was not released")
}

func runChangelogCommand(t *testing.T, dir string) {
	t.Helper()
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"changelog", "--root", dir})
	require.NoErrorf(t, cmd.Execute(), "changelog command\nstderr:\n%s", stderr.String())
}

func readRepoFile(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	require.NoErrorf(t, err, "read %s", name)
	return string(data)
}
