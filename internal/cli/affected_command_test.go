package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

// TestAffectedCommandComparesTwoCommitsWithTo drives the affected command end to
// end with --to, so the tip is an explicit commit rather than the working tree.
// The project changed in the commit range is affected; a project changed only in
// the working tree is not.
func TestAffectedCommandComparesTwoCommitsWithTo(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	commitAll(t, dir, "init projects")

	runGit(t, dir, "checkout", "-b", "feature")
	writeRepoFile(t, dir, "alpha/service.go", "package alpha\n")
	commitAll(t, dir, "feat: change alpha on the branch")

	runGit(t, dir, "checkout", "main")
	writeRepoFile(t, dir, "beta/service.go", "package beta\n") // uncommitted working-tree change

	out := runAffectedCommand(t, dir, "--to", "feature", "--include-unconfigured")

	assert.Contains(t, out, "example.com/alpha", "alpha changed in the commit range should be affected")
	assert.NotContains(t, out, "example.com/beta", "beta changed only in the working tree should be excluded")
}

// TestAffectedCommandUsesExplicitFileList drives the affected command with
// --files, so the changed set comes from the caller rather than a git diff. The
// repository has no changes after the initial commit, so a project appears only
// because a supplied path maps to it.
func TestAffectedCommandUsesExplicitFileList(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	commitAll(t, dir, "init projects")

	out := runAffectedCommand(t, dir, "--files", "alpha/service.go", "--include-unconfigured")

	assert.Contains(t, out, "example.com/alpha", "alpha from the supplied file list should be affected")
	assert.NotContains(t, out, "example.com/beta", "beta absent from the file list should be excluded")
}

// TestAffectedCommandReadsFileListFromStdin drives the affected command with
// --files -, so the changed set is read as newline-separated paths from stdin.
func TestAffectedCommandReadsFileListFromStdin(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	commitAll(t, dir, "init projects")

	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetIn(strings.NewReader("alpha/service.go\n"))
	cmd.SetArgs([]string{"affected", "--root", dir, "--files", "-", "--include-unconfigured"})
	require.NoErrorf(t, cmd.Execute(), "affected command\nstderr:\n%s", stderr.String())
	out := stdout.String()

	assert.Contains(t, out, "example.com/alpha", "alpha from the stdin file list should be affected")
	assert.NotContains(t, out, "example.com/beta", "beta absent from stdin should be excluded")
}

// TestAffectedCommandScopesToCommittedChanges drives the affected command with
// --committed, so the tip is HEAD rather than the working tree. A project changed
// in a branch commit is affected; a project changed only in the working tree is
// not.
func TestAffectedCommandScopesToCommittedChanges(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	commitAll(t, dir, "init projects")

	runGit(t, dir, "checkout", "-b", "feature")
	writeRepoFile(t, dir, "alpha/service.go", "package alpha\n")
	commitAll(t, dir, "feat: change alpha on the branch")
	writeRepoFile(t, dir, "beta/service.go", "package beta\n") // uncommitted working-tree change

	out := runAffectedCommand(t, dir, "--committed", "--include-unconfigured")

	assert.Contains(t, out, "example.com/alpha", "alpha committed on the branch should be affected")
	assert.NotContains(t, out, "example.com/beta", "beta changed only in the working tree should be excluded")
}

// TestAffectedCommandScopesToStagedChanges drives the affected command with
// --staged, so only changes added to the index count. A project with a staged
// change is affected; a project with an unstaged change is not.
func TestAffectedCommandScopesToStagedChanges(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	commitAll(t, dir, "init projects")

	writeRepoFile(t, dir, "alpha/service.go", "package alpha\n")
	runGit(t, dir, "add", "alpha/service.go")                  // staged
	writeRepoFile(t, dir, "beta/service.go", "package beta\n") // unstaged

	out := runAffectedCommand(t, dir, "--staged", "--include-unconfigured")

	assert.Contains(t, out, "example.com/alpha", "alpha with a staged change should be affected")
	assert.NotContains(t, out, "example.com/beta", "beta with an unstaged change should be excluded")
}

// TestAffectedCommandScopesToUncommittedChanges drives the affected command with
// --uncommitted, so the diff is the working tree against HEAD. A project with an
// uncommitted edit is affected; a project changed only in a commit is not.
func TestAffectedCommandScopesToUncommittedChanges(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "alpha/service.go", "package alpha\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/service.go", "package beta\n")
	commitAll(t, dir, "init projects")

	writeRepoFile(t, dir, "beta/service.go", "package beta // v2\n")
	commitAll(t, dir, "feat: change beta") // committed, must be excluded

	writeRepoFile(t, dir, "alpha/service.go", "package alpha // edited\n") // uncommitted modification

	out := runAffectedCommand(t, dir, "--uncommitted", "--include-unconfigured")

	assert.Contains(t, out, "example.com/alpha", "alpha with an uncommitted change should be affected")
	assert.NotContains(t, out, "example.com/beta", "beta changed only in a commit should be excluded")
}

// TestAffectedCommandRejectsContradictoryFlags confirms the source resolver is
// wired into the command: a contradictory flag combination surfaces as an error
// rather than being silently resolved.
func TestAffectedCommandRejectsContradictoryFlags(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	commitAll(t, dir, "init projects")

	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"affected", "--root", dir, "--staged", "--to", "HEAD"})
	assert.Error(t, cmd.Execute(), "affected with --staged and --to should error")
}

func runAffectedCommand(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(append([]string{"affected", "--root", dir}, args...))
	require.NoErrorf(t, cmd.Execute(), "affected command\nstderr:\n%s", stderr.String())
	return stdout.String()
}

// TestAffectedCommandIncludeUnconfiguredShowsUnconfiguredProject confirms the
// renamed flag includes projects without a utilitas.yaml.
func TestAffectedCommandIncludeUnconfiguredShowsUnconfiguredProject(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	commitAll(t, dir, "init projects")

	out := runAffectedCommand(t, dir, "--files", "alpha/service.go", "--include-unconfigured")

	assert.Contains(t, out, "example.com/alpha", "unconfigured alpha should appear under --include-unconfigured")
}

// TestAffectedCommandRejectsRenamedAllFlag confirms the old --all name is gone
// after the rename to --include-unconfigured.
func TestAffectedCommandRejectsRenamedAllFlag(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	commitAll(t, dir, "init projects")

	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"affected", "--root", dir, "--all"})
	assert.Error(t, cmd.Execute(), "affected --all should be an unknown-flag error after the rename")
}

// TestAffectedCommandComparesAgainstBaseBranch drives the affected command with
// --base, the comparison ref kept after the collapse. A project changed on the
// current branch since that base is affected; an unchanged one is not.
func TestAffectedCommandComparesAgainstBaseBranch(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	commitAll(t, dir, "init projects")

	runGit(t, dir, "checkout", "-b", "feature")
	writeRepoFile(t, dir, "alpha/service.go", "package alpha\n")
	commitAll(t, dir, "feat: change alpha on the branch")

	out := runAffectedCommand(t, dir, "--base", "main", "--include-unconfigured")

	assert.Contains(t, out, "example.com/alpha", "alpha changed since --base main should be affected")
	assert.NotContains(t, out, "example.com/beta", "unchanged beta should be excluded")
}

// TestAffectedCommandRejectsRemovedSinceFlag confirms --since is gone after the
// collapse into --base.
func TestAffectedCommandRejectsRemovedSinceFlag(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	commitAll(t, dir, "init projects")

	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"affected", "--root", dir, "--since", "HEAD"})
	err := cmd.Execute()
	require.Error(t, err, "affected --since should error after removal")
	assert.ErrorContains(t, err, "unknown flag", "should be an unknown-flag error")
}
