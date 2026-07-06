package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestPublishCommandRegistersFlags(t *testing.T) {
	cmd := subcommand(t, "publish")
	for _, name := range []string{"write", "include-unconfigured"} {
		if cmd.Flags().Lookup(name) == nil {
			t.Errorf("publish command is missing the --%s flag", name)
		}
	}
}

// installFakeNpm puts a fake `npm` on PATH that records its arguments into a file
// in its own working directory, so a command test can confirm npm ran in the
// project directory without a real registry.
func installFakeNpm(t *testing.T, code int) {
	t.Helper()
	binDir := t.TempDir()
	script := "#!/bin/sh\necho \"$@\" > npm-ran\nexit " + strconv.Itoa(code) + "\n"
	if err := os.WriteFile(filepath.Join(binDir, "npm"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestPublishCommandWritePublishesNodeProjectThroughNpm(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "web"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "web", "package.json"), []byte(`{"name":"@org/web","version":"1.0.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "web", "utilitas.yaml"), []byte("version: 1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	installFakeNpm(t, 0)
	t.Chdir(dir) // the command shells out relative to the workspace root, like run

	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"publish", "--write"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("publish --write: %v\nstderr:\n%s", err, stderr.String())
	}

	ran, err := os.ReadFile(filepath.Join(dir, "web", "npm-ran"))
	if err != nil {
		t.Fatalf("npm publish did not run in the project directory: %v", err)
	}
	if strings.TrimSpace(string(ran)) != "publish" {
		t.Errorf("npm args = %q, want \"publish\"", strings.TrimSpace(string(ran)))
	}
	if !strings.Contains(stdout.String(), "published @org/web@1.0.0") {
		t.Errorf("command should report the publish\n%s", stdout.String())
	}
}
