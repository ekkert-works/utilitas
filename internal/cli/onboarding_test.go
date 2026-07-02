package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/adapters/manifest"
	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/onboarding"
)

func writeWorkspaceFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readWorkspaceFile(t *testing.T, root, rel string) (string, bool) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if os.IsNotExist(err) {
		return "", false
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(data), true
}

func TestOnboardingAppliesPlanAndPrintsExamples(t *testing.T) {
	dir := t.TempDir()
	writeWorkspaceFile(t, dir, "api/go.mod", "module example.com/api\n")

	var out bytes.Buffer
	prereqs := onboarding.Prerequisites{GitInstalled: true, BaseBranch: "main"}
	store := manifest.New(filepath.Join(dir, ".utilitas"))
	if err := cli.RunOnboard(dir, store, prereqs, false, &out); err != nil {
		t.Fatalf("RunOnboard: %v", err)
	}

	if _, ok := readWorkspaceFile(t, dir, ".utilitas/manifest.json"); !ok {
		t.Error("onboarding should cache the discovery manifest")
	}
	gitignore, ok := readWorkspaceFile(t, dir, ".gitignore")
	if !ok || !strings.Contains(gitignore, ".utilitas/") {
		t.Errorf(".gitignore should ignore the cache dir, got %q", gitignore)
	}
	if _, ok := readWorkspaceFile(t, dir, "CODEOWNERS"); !ok {
		t.Error("CODEOWNERS should have been created")
	}
	config, ok := readWorkspaceFile(t, dir, "api/utilitas.yaml")
	if !ok || !strings.Contains(config, "name: example.com/api") {
		t.Errorf("api/utilitas.yaml should have been scaffolded, got %q", config)
	}

	text := out.String()
	if !strings.Contains(text, "utilitas run test") {
		t.Errorf("report should list example commands:\n%s", text)
	}
	if !strings.Contains(text, "main") {
		t.Errorf("report should mention the detected base branch:\n%s", text)
	}
}

func TestOnboardingDryRunDoesNotModifyWorkspace(t *testing.T) {
	dir := t.TempDir()
	writeWorkspaceFile(t, dir, "api/go.mod", "module example.com/api\n")

	var out bytes.Buffer
	prereqs := onboarding.Prerequisites{GitInstalled: true, BaseBranch: "main"}
	store := manifest.New(filepath.Join(dir, ".utilitas"))
	if err := cli.RunOnboard(dir, store, prereqs, true, &out); err != nil {
		t.Fatalf("RunOnboard: %v", err)
	}

	for _, path := range []string{".gitignore", "CODEOWNERS", "api/utilitas.yaml", ".utilitas/manifest.json"} {
		if _, ok := readWorkspaceFile(t, dir, path); ok {
			t.Errorf("dry-run must not write %s", path)
		}
	}

	text := out.String()
	if !strings.Contains(text, "plan") {
		t.Errorf("dry-run should report planned actions:\n%s", text)
	}
	if !strings.Contains(text, "utilitas run test") {
		t.Errorf("dry-run should still show examples:\n%s", text)
	}
}
