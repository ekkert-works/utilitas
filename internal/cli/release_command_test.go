package cli_test

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestReleaseCommandRegistersFlags(t *testing.T) {
	cmd := subcommand(t, "release")
	for _, name := range []string{"write", "push", "base", "include-unconfigured"} {
		if cmd.Flags().Lookup(name) == nil {
			t.Errorf("release command is missing the --%s flag", name)
		}
	}
}

func TestReleaseCommandPreviewsPlanWithoutCommitting(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "go.mod", "module example.com/thing\n\ngo 1.21\n")
	writeRepoFile(t, dir, "utilitas.yaml", "version: 1.0.0\n")
	commitAll(t, dir, "feat: initial thing")

	out := runReleaseCommand(t, "release", "--root", dir)

	if !strings.Contains(out, "example.com/thing") || !strings.Contains(out, "Would write:") {
		t.Errorf("preview output missing the plan or intended actions:\n%s", out)
	}
	if subject := gitCapture(t, dir, "log", "-1", "--pretty=%s"); subject != "feat: initial thing" {
		t.Errorf("preview must not commit, HEAD subject = %q", subject)
	}
}

func TestReleaseCommandWriteCommitsAndTags(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "go.mod", "module example.com/thing\n\ngo 1.21\n")
	writeRepoFile(t, dir, "utilitas.yaml", "version: 1.0.0\n")
	commitAll(t, dir, "feat: initial thing")

	runReleaseCommand(t, "release", "--root", dir, "--write")

	bumped, _ := readWorkspaceFile(t, dir, "utilitas.yaml")
	if !strings.Contains(bumped, "version: 1.1.0") {
		t.Errorf("utilitas.yaml was not bumped:\n%s", bumped)
	}
	if _, ok := readWorkspaceFile(t, dir, "CHANGELOG.md"); !ok {
		t.Error("CHANGELOG.md was not written")
	}
	if subject := gitCapture(t, dir, "log", "-1", "--pretty=%s"); subject != "chore(release): example.com/thing@1.1.0" {
		t.Errorf("HEAD subject = %q, want the release commit", subject)
	}
	if typ := gitCapture(t, dir, "for-each-ref", "--format=%(objecttype)", "refs/tags/example.com/thing@1.1.0"); typ != "tag" {
		t.Errorf("release tag was not created, got %q", typ)
	}
}

func TestReleaseCommandLockstepConvergesAndTagsEveryProject(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "utilitas.yaml", "versioning: lockstep\n")
	writeRepoFile(t, dir, "alpha/go.mod", "module example.com/alpha\n\ngo 1.21\n")
	writeRepoFile(t, dir, "alpha/utilitas.yaml", "version: 2.0.0\n")
	writeRepoFile(t, dir, "beta/go.mod", "module example.com/beta\n\ngo 1.21\n")
	writeRepoFile(t, dir, "beta/utilitas.yaml", "version: 1.5.0\n")
	commitAll(t, dir, "chore: scaffold")

	writeRepoFile(t, dir, "alpha/feature.go", "package alpha\n")
	commitAll(t, dir, "feat: alpha feature")

	runReleaseCommand(t, "release", "--root", dir, "--write")

	// The shared version is the highest current (2.0.0) plus the highest bump
	// (minor). Every project is written to it, converging beta from 1.5.0.
	for _, project := range []string{"alpha", "beta"} {
		bumped, _ := readWorkspaceFile(t, dir, project+"/utilitas.yaml")
		if !strings.Contains(bumped, "version: 2.1.0") {
			t.Errorf("%s/utilitas.yaml =\n%q\nwant version 2.1.0 in lockstep", project, bumped)
		}
		tag := "example.com/" + project + "@2.1.0"
		if typ := gitCapture(t, dir, "for-each-ref", "--format=%(objecttype)", "refs/tags/"+tag); typ != "tag" {
			t.Errorf("tag %s was not created, got %q", tag, typ)
		}
	}
}

func subcommand(t *testing.T, name string) *cobra.Command {
	t.Helper()
	for _, c := range cli.NewRootCommand().Commands() {
		if c.Name() == name {
			return c
		}
	}
	t.Fatalf("no %q subcommand", name)
	return nil
}

func runReleaseCommand(t *testing.T, args ...string) string {
	t.Helper()
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("release command %v: %v\nstderr:\n%s", args, err, stderr.String())
	}
	return stdout.String()
}

func gitCapture(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
