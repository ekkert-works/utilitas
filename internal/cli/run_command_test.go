package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/cli"
)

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

	if !strings.Contains(out, "example.com/alpha") {
		t.Errorf("run output = %q, want example.com/alpha changed in the commit range", out)
	}
	if strings.Contains(out, "example.com/beta") {
		t.Errorf("run output = %q, must exclude example.com/beta changed only in the working tree", out)
	}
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

	if !strings.Contains(out, "example.com/alpha") {
		t.Errorf("run output = %q, want example.com/alpha from the supplied file list", out)
	}
	if strings.Contains(out, "example.com/beta") {
		t.Errorf("run output = %q, must exclude example.com/beta absent from the file list", out)
	}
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

	if !strings.Contains(out, "example.com/alpha") {
		t.Errorf("run output = %q, want example.com/alpha with a staged change", out)
	}
	if strings.Contains(out, "example.com/beta") {
		t.Errorf("run output = %q, must exclude example.com/beta with an unstaged change", out)
	}
}

func runRunCommand(t *testing.T, args ...string) string {
	t.Helper()
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(append([]string{"run"}, args...))
	if err := cmd.Execute(); err != nil {
		t.Fatalf("run command: %v\nstderr:\n%s", err, stderr.String())
	}
	return stdout.String()
}
