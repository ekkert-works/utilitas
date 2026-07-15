package cli_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestBootstrapRepoWritesRootFiles(t *testing.T) {
	dir := t.TempDir()

	var out bytes.Buffer
	require.NoError(t, cli.RunBootstrapRepo(dir, "myrepo", "1.26.4", false, &out))

	for _, rel := range []string{"myrepo/go.work", "myrepo/utilitas.yaml", "myrepo/.gitignore", "myrepo/README.md"} {
		_, ok := readWorkspaceFile(t, dir, rel)
		assert.Truef(t, ok, "%s should have been written", rel)
	}

	work, _ := readWorkspaceFile(t, dir, "myrepo/go.work")
	assert.Contains(t, work, "go 1.26.4", "go.work should carry the Go version")
	assert.Contains(t, out.String(), "create", "report should print a create line")
}

func TestBootstrapRepoDryRunWritesNothing(t *testing.T) {
	dir := t.TempDir()

	var out bytes.Buffer
	require.NoError(t, cli.RunBootstrapRepo(dir, "myrepo", "1.26.4", true, &out))

	for _, rel := range []string{"myrepo/go.work", "myrepo/utilitas.yaml", "myrepo/.gitignore", "myrepo/README.md"} {
		_, ok := readWorkspaceFile(t, dir, rel)
		assert.Falsef(t, ok, "dry-run must not write %s", rel)
	}
	assert.Contains(t, out.String(), "plan", "dry-run should report planned actions")
}

func TestBootstrapAppWritesSkeletonAndUpdatesGoWork(t *testing.T) {
	dir := t.TempDir()
	writeWorkspaceFile(t, dir, "go.work", "go 1.26.4\n")

	var out bytes.Buffer
	require.NoError(t, cli.RunBootstrapApp(dir, "payments", "github.com/org/repo/payments", "1.26.4", false, &out))

	for _, rel := range []string{
		"payments/go.mod",
		"payments/cmd/payments/main.go",
		"payments/internal/greet/greet.go",
		"payments/internal/greet/greet_test.go",
		"payments/internal/adapters/adapters.go",
		"payments/internal/architecture/boundary_test.go",
		"payments/utilitas.yaml",
	} {
		_, ok := readWorkspaceFile(t, dir, rel)
		assert.Truef(t, ok, "%s should have been written", rel)
	}

	work, _ := readWorkspaceFile(t, dir, "go.work")
	assert.Contains(t, work, "use ./payments", "go.work should register the app")
	assert.Contains(t, out.String(), "create", "report should print a create line")
}

func TestBootstrapAppDryRunWritesNothing(t *testing.T) {
	dir := t.TempDir()
	writeWorkspaceFile(t, dir, "go.work", "go 1.26.4\n")

	var out bytes.Buffer
	require.NoError(t, cli.RunBootstrapApp(dir, "payments", "github.com/org/repo/payments", "1.26.4", true, &out))

	_, ok := readWorkspaceFile(t, dir, "payments/go.mod")
	assert.False(t, ok, "dry-run must not write the app module")

	work, _ := readWorkspaceFile(t, dir, "go.work")
	assert.NotContains(t, work, "use ./payments", "dry-run must not modify go.work")
	assert.Contains(t, out.String(), "plan", "dry-run should report planned actions")
}

func TestBootstrapCommandRegistersSubcommands(t *testing.T) {
	subs := map[string]bool{}
	found := false
	for _, c := range cli.NewRootCommand().Commands() {
		if c.Name() != "bootstrap" {
			continue
		}
		found = true
		for _, sub := range c.Commands() {
			subs[sub.Name()] = true
		}
	}

	require.True(t, found, "bootstrap command should be registered")
	assert.True(t, subs["repo"], "bootstrap should have a repo subcommand")
	assert.True(t, subs["app"], "bootstrap should have an app subcommand")
}
