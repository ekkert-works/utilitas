package cli_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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

	if !strings.Contains(out, "example.com/thing") {
		t.Fatalf("version output = %q, want it to list example.com/thing", out)
	}
	if !strings.Contains(out, "minor") || !strings.Contains(out, "1.1.0") {
		t.Errorf("version output = %q, want a minor bump to 1.1.0 from the full history", out)
	}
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

	if !strings.Contains(out, "patch") || !strings.Contains(out, "1.0.1") {
		t.Errorf("version output = %q, want a patch bump to 1.0.1 counting only the post-tag fix", out)
	}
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

	if !strings.Contains(out, "example.com/alpha") || !strings.Contains(out, "1.1.0") {
		t.Errorf("version output = %q, want alpha bumped to 1.1.0 from its own baseline", out)
	}
	if strings.Contains(out, "example.com/beta") {
		t.Errorf("version output = %q, want beta absent (tagged at HEAD, empty range)", out)
	}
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
		if !strings.Contains(out, project) {
			t.Errorf("version output = %q, want %s bumped in lockstep", out, project)
		}
	}
	if strings.Count(out, "2.1.0") < 2 {
		t.Errorf("version output = %q, want both projects at the shared 2.1.0", out)
	}
}

func runVersionCommand(t *testing.T, dir string) string {
	t.Helper()
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"version", "--root", dir})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("version command: %v\nstderr:\n%s", err, stderr.String())
	}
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
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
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
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
