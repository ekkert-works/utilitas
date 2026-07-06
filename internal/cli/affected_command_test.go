package cli_test

import (
	"bytes"
	"strings"
	"testing"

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

	if !strings.Contains(out, "example.com/alpha") {
		t.Errorf("affected output = %q, want example.com/alpha changed in the commit range", out)
	}
	if strings.Contains(out, "example.com/beta") {
		t.Errorf("affected output = %q, must exclude example.com/beta changed only in the working tree", out)
	}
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

	if !strings.Contains(out, "example.com/alpha") {
		t.Errorf("affected output = %q, want example.com/alpha from the supplied file list", out)
	}
	if strings.Contains(out, "example.com/beta") {
		t.Errorf("affected output = %q, must exclude example.com/beta absent from the file list", out)
	}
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
	if err := cmd.Execute(); err != nil {
		t.Fatalf("affected command: %v\nstderr:\n%s", err, stderr.String())
	}
	out := stdout.String()

	if !strings.Contains(out, "example.com/alpha") {
		t.Errorf("affected output = %q, want example.com/alpha from the stdin file list", out)
	}
	if strings.Contains(out, "example.com/beta") {
		t.Errorf("affected output = %q, must exclude example.com/beta absent from stdin", out)
	}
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

	if !strings.Contains(out, "example.com/alpha") {
		t.Errorf("affected output = %q, want example.com/alpha committed on the branch", out)
	}
	if strings.Contains(out, "example.com/beta") {
		t.Errorf("affected output = %q, must exclude example.com/beta changed only in the working tree", out)
	}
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

	if !strings.Contains(out, "example.com/alpha") {
		t.Errorf("affected output = %q, want example.com/alpha with a staged change", out)
	}
	if strings.Contains(out, "example.com/beta") {
		t.Errorf("affected output = %q, must exclude example.com/beta with an unstaged change", out)
	}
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

	if !strings.Contains(out, "example.com/alpha") {
		t.Errorf("affected output = %q, want example.com/alpha with an uncommitted change", out)
	}
	if strings.Contains(out, "example.com/beta") {
		t.Errorf("affected output = %q, must exclude example.com/beta changed only in a commit", out)
	}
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
	if err := cmd.Execute(); err == nil {
		t.Errorf("affected command with --staged and --to = nil error, want an error")
	}
}

func runAffectedCommand(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(append([]string{"affected", "--root", dir}, args...))
	if err := cmd.Execute(); err != nil {
		t.Fatalf("affected command: %v\nstderr:\n%s", err, stderr.String())
	}
	return stdout.String()
}

// TestAffectedCommandIncludeUnconfiguredShowsUnconfiguredProject confirms the
// renamed flag includes projects without a utilitas.yaml.
func TestAffectedCommandIncludeUnconfiguredShowsUnconfiguredProject(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	commitAll(t, dir, "init projects")

	out := runAffectedCommand(t, dir, "--files", "alpha/service.go", "--include-unconfigured")

	if !strings.Contains(out, "example.com/alpha") {
		t.Errorf("affected output = %q, want unconfigured example.com/alpha under --include-unconfigured", out)
	}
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
	if err := cmd.Execute(); err == nil {
		t.Error("affected --all = nil error, want an unknown-flag error after the rename")
	}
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

	if !strings.Contains(out, "example.com/alpha") {
		t.Errorf("affected output = %q, want example.com/alpha changed since --base main", out)
	}
	if strings.Contains(out, "example.com/beta") {
		t.Errorf("affected output = %q, must exclude unchanged example.com/beta", out)
	}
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
	if err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Errorf("affected --since err = %v, want an unknown-flag error after removal", err)
	}
}
