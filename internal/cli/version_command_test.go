package cli_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

// TestVersionCommandComputesFullHistoryWhenNoTags drives the version command end
// to end through a real git repository on the base branch with no tags. This is
// the command-level form of the original defect, where the release range was
// main..HEAD and produced no output on the base branch.
func TestVersionCommandComputesFullHistoryWhenNoTags(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "go.mod", "module example.com/thing\n\ngo 1.21\n")
	writeRepoFile(t, dir, "utilitas.yaml", "version: 1.0.0\n")
	commitAll(t, dir, "feat: initial thing")

	out := runVersionCommand(t, dir)

	require.Contains(t, out, "example.com/thing", "version output should list example.com/thing")
	assert.Contains(t, out, "minor", "want a minor bump from the full history")
	assert.Contains(t, out, "1.1.0", "want a bump to 1.1.0 from the full history")
}

// TestVersionCommandCountsOnlyCommitsSinceLastTag proves the range starts at the
// most recent release tag: only the commit after the tag counts, so the initial
// feat is excluded and the bump is a patch rather than the minor the full history
// would produce.
func TestVersionCommandCountsOnlyCommitsSinceLastTag(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "go.mod", "module example.com/thing\n\ngo 1.21\n")
	writeRepoFile(t, dir, "utilitas.yaml", "version: 1.0.0\n")
	commitAll(t, dir, "feat: initial thing")
	runGit(t, dir, "tag", "-a", "example.com/thing@1.0.0", "-m", "Release example.com/thing 1.0.0")

	writeRepoFile(t, dir, "fix.go", "package thing\n")
	commitAll(t, dir, "fix: correct a thing")

	out := runVersionCommand(t, dir)

	assert.Contains(t, out, "patch", "want a patch bump counting only the post-tag fix")
	assert.Contains(t, out, "1.0.1", "want a patch bump to 1.0.1")
}

// TestVersionCommandUsesEachProjectsOwnBaseline proves the default independent
// mode ranges each project from its own last tag. alpha was tagged before its
// feat landed, so it must still bump; beta was tagged at HEAD. The old global
// baseline (the single most recent tag, beta's) would miss alpha's feat entirely.
func TestVersionCommandUsesEachProjectsOwnBaseline(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "alpha/utilitas.yaml", "version: 1.0.0\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/utilitas.yaml", "version: 1.0.0\n")
	commitAll(t, dir, "chore: scaffold")
	runGit(t, dir, "tag", "-a", "example.com/alpha@1.0.0", "-m", "Release alpha 1.0.0")

	writeRepoFile(t, dir, "alpha/feature.go", "package alpha\n")
	commitAll(t, dir, "feat: alpha feature")

	writeRepoFile(t, dir, "beta/feature.go", "package beta\n")
	commitAll(t, dir, "feat: beta feature")
	runGit(t, dir, "tag", "-a", "example.com/beta@1.0.0", "-m", "Release beta 1.0.0")

	out := runVersionCommand(t, dir)

	assert.Contains(t, out, "example.com/alpha", "alpha should bump from its own baseline")
	assert.Contains(t, out, "1.1.0", "alpha should bump to 1.1.0")
	assert.NotContains(t, out, "example.com/beta", "beta should be absent (tagged at HEAD, empty range)")
}

// TestVersionCommandLockstepBumpsEveryProjectToTheSharedVersion drives lockstep
// mode: a single feat touching alpha bumps every project to one shared version,
// computed from the highest current version among them (2.0.0), so both converge
// to 2.1.0 even though beta saw no commit.
func TestVersionCommandLockstepBumpsEveryProjectToTheSharedVersion(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "utilitas.yaml", "versioning: lockstep\n")
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "alpha/utilitas.yaml", "version: 2.0.0\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/utilitas.yaml", "version: 1.5.0\n")
	commitAll(t, dir, "chore: scaffold")

	writeRepoFile(t, dir, "alpha/feature.go", "package alpha\n")
	commitAll(t, dir, "feat: alpha feature")

	out := runVersionCommand(t, dir)

	for _, project := range []string{"example.com/alpha", "example.com/beta"} {
		assert.Containsf(t, out, project, "%s should be bumped in lockstep", project)
	}
	assert.GreaterOrEqual(t, strings.Count(out, "2.1.0"), 2, "both projects should be at the shared 2.1.0")
}

func runVersionCommand(t *testing.T, dir string) string {
	t.Helper()
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"version", "--root", dir})
	require.NoErrorf(t, cmd.Execute(), "version command\nstderr:\n%s", stderr.String())
	return stdout.String()
}

func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "commit.gpgsign", "false")
	return dir
}

func writeRepoFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func commitAll(t *testing.T, dir, message string) {
	t.Helper()
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-m", message)
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoErrorf(t, err, "git %v\n%s", args, out)
}
