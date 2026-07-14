package cli_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

// TestRunCommandWithoutScopeFlagsRunsEveryProject drives the run command with no
// change-scope flag against a clean tree on main, where a scoped run would find
// nothing affected. With no scope flag, run manages every project and lets the
// cache decide replay versus execute.
func TestRunCommandWithoutScopeFlagsRunsEveryProject(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "alpha/utilitas.yaml", "tasks:\n  build: echo built\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/utilitas.yaml", "tasks:\n  build: echo built\n")
	commitAll(t, dir, "init projects")

	t.Chdir(dir)
	out := runRunCommand(t, "build")

	for _, name := range []string{"example.com/alpha", "example.com/beta"} {
		assert.Containsf(t, out, name, "run with no scope flag should run %q", name)
	}
}

// TestRunCommandComparesTwoCommitsWithTo drives the run command end to end with
// --to, so the tip is an explicit commit rather than the working tree. Only the
// project changed in the commit range runs the task; a project changed only in
// the working tree does not. The command runs from the repository root, since a
// task's working directory is its project path relative to that root.
func TestRunCommandComparesTwoCommitsWithTo(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "alpha/utilitas.yaml", "tasks:\n  build: echo built\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/utilitas.yaml", "tasks:\n  build: echo built\n")
	commitAll(t, dir, "init projects")

	runGit(t, dir, "checkout", "-b", "feature")
	writeRepoFile(t, dir, "alpha/service.go", "package alpha\n")
	commitAll(t, dir, "feat: change alpha on the branch")

	runGit(t, dir, "checkout", "main")
	writeRepoFile(t, dir, "beta/service.go", "package beta\n") // uncommitted working-tree change

	t.Chdir(dir)
	out := runRunCommand(t, "build", "--to", "feature")

	assert.Contains(t, out, "example.com/alpha", "alpha changed in the commit range should run")
	assert.NotContains(t, out, "example.com/beta", "beta changed only in the working tree should be excluded")
}

// TestRunCommandUsesExplicitFileList drives the run command with --files, so the
// changed set comes from the caller rather than a git diff. Only the project a
// supplied path maps to runs the task.
func TestRunCommandUsesExplicitFileList(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "alpha/utilitas.yaml", "tasks:\n  build: echo built\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/utilitas.yaml", "tasks:\n  build: echo built\n")
	commitAll(t, dir, "init projects")

	t.Chdir(dir)
	out := runRunCommand(t, "build", "--files", "alpha/service.go")

	assert.Contains(t, out, "example.com/alpha", "alpha from the supplied file list should run")
	assert.NotContains(t, out, "example.com/beta", "beta absent from the file list should be excluded")
}

// TestRunCommandScopesToStagedChanges drives the run command with --staged, so
// only projects with a change added to the index run the task.
func TestRunCommandScopesToStagedChanges(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "alpha/utilitas.yaml", "tasks:\n  build: echo built\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/utilitas.yaml", "tasks:\n  build: echo built\n")
	commitAll(t, dir, "init projects")

	writeRepoFile(t, dir, "alpha/service.go", "package alpha\n")
	runGit(t, dir, "add", "alpha/service.go")                  // staged
	writeRepoFile(t, dir, "beta/service.go", "package beta\n") // unstaged

	t.Chdir(dir)
	out := runRunCommand(t, "build", "--staged")

	assert.Contains(t, out, "example.com/alpha", "alpha with a staged change should run")
	assert.NotContains(t, out, "example.com/beta", "beta with an unstaged change should be excluded")
}

// TestRunCommandContinuePastFailedDependency drives the run command with
// --continue against a workspace where a dependency's task fails. web depends on
// api and api's build exits non-zero; with --continue, web's build still runs
// (its output appears) while the command still exits non-zero for api's failure.
func TestRunCommandContinuePastFailedDependency(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "api/go.mod", "module example.com/api\n\ngo 1.21\n")
	writeRepoFile(t, dir, "api/utilitas.yaml", "tasks:\n  build: exit 1\n")
	writeRepoFile(t, dir, "web/go.mod", "module example.com/web\n\ngo 1.21\n\nrequire example.com/api v0.0.0\n")
	writeRepoFile(t, dir, "web/utilitas.yaml", "tasks:\n  build: echo web-built\n")
	commitAll(t, dir, "init projects")

	t.Chdir(dir)
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"run", "build", "--continue", "--files", "api/service.go"})
	err := cmd.Execute()

	require.Errorf(t, err, "run --continue should exit non-zero because api's task failed\nstdout:\n%s", stdout.String())
	assert.Containsf(t, stdout.String(), "web-built", "web's task should run under --continue despite api failing\nstderr:\n%s", stderr.String())
}

// TestRunCommandNoCacheFlagBypassesTheCache drives the run command with
// --no-cache after a first run has populated the on-disk cache. A plain second
// run replays from the cache; the --no-cache run executes instead.
func TestRunCommandNoCacheFlagBypassesTheCache(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "alpha/utilitas.yaml", "tasks:\n  build: echo built\n")
	commitAll(t, dir, "init project")

	t.Chdir(dir)
	runRunCommand(t, "build", "--files", "alpha/service.go") // first run populates the cache

	cached := runRunCommand(t, "build", "--files", "alpha/service.go")
	require.Contains(t, cached, "cached", "a second run over the same change set should replay from the cache")

	bypassed := runRunCommand(t, "build", "--files", "alpha/service.go", "--no-cache")
	assert.NotContains(t, bypassed, "cached", "--no-cache should execute the task instead of replaying from the cache")
}

func runRunCommand(t *testing.T, args ...string) string {
	t.Helper()
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(append([]string{"run"}, args...))
	require.NoErrorf(t, cmd.Execute(), "run command\nstderr:\n%s", stderr.String())
	return stdout.String()
}
