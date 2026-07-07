package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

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
	if !contains(alpha, "## 1.1.0") || !contains(alpha, "alpha feature") {
		t.Errorf("alpha/CHANGELOG.md =\n%q\nwant a 1.1.0 section listing the feat", alpha)
	}
	if _, err := os.Stat(filepath.Join(dir, "beta", "CHANGELOG.md")); !os.IsNotExist(err) {
		t.Errorf("beta/CHANGELOG.md should not exist; beta was not released")
	}
}

func runChangelogCommand(t *testing.T, dir string) {
	t.Helper()
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"changelog", "--root", dir})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("changelog command: %v\nstderr:\n%s", err, stderr.String())
	}
}

func readRepoFile(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(data)
}

func contains(haystack, needle string) bool {
	return bytes.Contains([]byte(haystack), []byte(needle))
}
