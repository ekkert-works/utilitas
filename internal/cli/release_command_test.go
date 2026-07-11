package cli_test

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestReleaseCommandRegistersFlags(t *testing.T) {
	cmd := subcommand(t, "release")
	for _, name := range []string{"write", "push", "base", "include-unconfigured"} {
		assert.NotNilf(t, cmd.Flags().Lookup(name), "release command is missing the --%s flag", name)
	}
}

func TestReleaseCommandPreviewsPlanWithoutCommitting(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "go.mod", "module example.com/thing\n\ngo 1.21\n")
	writeRepoFile(t, dir, "utilitas.yaml", "version: 1.0.0\n")
	commitAll(t, dir, "feat: initial thing")

	out := runReleaseCommand(t, "release", "--root", dir)

	assert.Contains(t, out, "example.com/thing", "preview should name the project")
	assert.Contains(t, out, "Would write:", "preview should list the intended actions")
	assert.Equal(t, "feat: initial thing", gitCapture(t, dir, "log", "-1", "--pretty=%s"), "preview must not commit")
}

func TestReleaseCommandWriteCommitsAndTags(t *testing.T) {
	dir := newRepo(t)
	writeRepoFile(t, dir, "go.mod", "module example.com/thing\n\ngo 1.21\n")
	writeRepoFile(t, dir, "utilitas.yaml", "version: 1.0.0\n")
	commitAll(t, dir, "feat: initial thing")

	runReleaseCommand(t, "release", "--root", dir, "--write")

	bumped, _ := readWorkspaceFile(t, dir, "utilitas.yaml")
	assert.Contains(t, bumped, "version: 1.1.0", "utilitas.yaml should be bumped")
	_, ok := readWorkspaceFile(t, dir, "CHANGELOG.md")
	assert.True(t, ok, "CHANGELOG.md was not written")
	assert.Equal(t, "chore(release): example.com/thing@1.1.0", gitCapture(t, dir, "log", "-1", "--pretty=%s"), "HEAD should be the release commit")
	assert.Equal(t, "tag", gitCapture(t, dir, "for-each-ref", "--format=%(objecttype)", "refs/tags/example.com/thing@1.1.0"), "release tag should be created")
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
		assert.Containsf(t, bumped, "version: 2.1.0", "%s/utilitas.yaml should be version 2.1.0 in lockstep", project)
		tag := "example.com/" + project + "@2.1.0"
		assert.Equalf(t, "tag", gitCapture(t, dir, "for-each-ref", "--format=%(objecttype)", "refs/tags/"+tag), "tag %s should be created", tag)
	}
}

func subcommand(t *testing.T, name string) *cobra.Command {
	t.Helper()
	for _, c := range cli.NewRootCommand().Commands() {
		if c.Name() == name {
			return c
		}
	}
	require.Failf(t, "subcommand not found", "no %q subcommand", name)
	return nil
}

func runReleaseCommand(t *testing.T, args ...string) string {
	t.Helper()
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(args)
	require.NoErrorf(t, cmd.Execute(), "release command %v\nstderr:\n%s", args, stderr.String())
	return stdout.String()
}

func gitCapture(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoErrorf(t, err, "git %v\n%s", args, out)
	return strings.TrimSpace(string(out))
}
