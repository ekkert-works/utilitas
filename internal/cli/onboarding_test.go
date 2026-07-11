package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/onboarding"
)

func writeWorkspaceFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
	require.NoError(t, os.WriteFile(full, []byte(content), 0o644))
}

func readWorkspaceFile(t *testing.T, root, rel string) (string, bool) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if os.IsNotExist(err) {
		return "", false
	}
	require.NoError(t, err)
	return string(data), true
}

func TestOnboardingAppliesPlanAndPrintsExamples(t *testing.T) {
	dir := t.TempDir()
	writeWorkspaceFile(t, dir, "api/go.mod", "module example.com/api\n")

	var out bytes.Buffer
	prereqs := onboarding.Prerequisites{GitInstalled: true, BaseBranch: "main"}
	require.NoError(t, cli.RunOnboard(dir, prereqs, false, &out))

	gitignore, gitignoreOK := readWorkspaceFile(t, dir, ".gitignore")
	require.True(t, gitignoreOK, ".gitignore should exist")
	assert.Contains(t, gitignore, ".utilitas/", ".gitignore should ignore the cache dir")

	_, codeownersOK := readWorkspaceFile(t, dir, "CODEOWNERS")
	assert.True(t, codeownersOK, "CODEOWNERS should have been created")

	config, configOK := readWorkspaceFile(t, dir, "api/utilitas.yaml")
	require.True(t, configOK, "api/utilitas.yaml should exist")
	assert.Contains(t, config, "name: example.com/api", "api/utilitas.yaml should have been scaffolded")

	text := out.String()
	assert.Contains(t, text, "utilitas run test", "report should list example commands")
	assert.Contains(t, text, "main", "report should mention the detected base branch")
}

func TestOnboardingDryRunDoesNotModifyWorkspace(t *testing.T) {
	dir := t.TempDir()
	writeWorkspaceFile(t, dir, "api/go.mod", "module example.com/api\n")

	var out bytes.Buffer
	prereqs := onboarding.Prerequisites{GitInstalled: true, BaseBranch: "main"}
	require.NoError(t, cli.RunOnboard(dir, prereqs, true, &out))

	for _, path := range []string{".gitignore", "CODEOWNERS", "api/utilitas.yaml"} {
		_, ok := readWorkspaceFile(t, dir, path)
		assert.Falsef(t, ok, "dry-run must not write %s", path)
	}

	text := out.String()
	assert.Contains(t, text, "plan", "dry-run should report planned actions")
	assert.Contains(t, text, "utilitas run test", "dry-run should still show examples")
}
