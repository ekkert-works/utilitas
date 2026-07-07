package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/cli"
)

// runGraphCommand drives the graph command end to end against a workspace on disk,
// returning its stdout, stderr, and the execution error.
func runGraphCommand(t *testing.T, dir string, args ...string) (string, string, error) {
	t.Helper()
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(append([]string{"graph", "--root", dir}, args...))
	err := cmd.Execute()
	return stdout.String(), stderr.String(), err
}

// writeChainWorkspace lays down web -> api -> db on disk with short names.
func writeChainWorkspace(t *testing.T, dir string) {
	t.Helper()
	writeRepoFile(t, dir, "web/go.mod", "module example.com/web\n\nrequire example.com/api v0.0.0\n")
	writeRepoFile(t, dir, "web/utilitas.yaml", "name: web\n")
	writeRepoFile(t, dir, "api/go.mod", "module example.com/api\n\nrequire example.com/db v0.0.0\n")
	writeRepoFile(t, dir, "api/utilitas.yaml", "name: api\n")
	writeRepoFile(t, dir, "db/go.mod", "module example.com/db\n")
	writeRepoFile(t, dir, "db/utilitas.yaml", "name: db\n")
}

func TestGraphCommandFormatTreeEmitsTree(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	stdout, stderr, err := runGraphCommand(t, dir, "--format", "tree")
	if err != nil {
		t.Fatalf("graph command: %v\nstderr:\n%s", err, stderr)
	}

	want := "web\n└── api\n    └── db\n"
	if stdout != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", stdout, want)
	}
}

func TestGraphCommandJSONFlagStillEmitsJSON(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	stdout, stderr, err := runGraphCommand(t, dir, "--json")
	if err != nil {
		t.Fatalf("graph command: %v\nstderr:\n%s", err, stderr)
	}

	var got struct {
		Nodes []string `json:"nodes"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\n%s", err, stdout)
	}
	if !strings.Contains(stderr, "deprecated") {
		t.Errorf("stderr should warn that --json is deprecated\n%s", stderr)
	}
}

func TestGraphCommandJSONAndFormatAreMutuallyExclusive(t *testing.T) {
	dir := t.TempDir()
	writeChainWorkspace(t, dir)

	_, _, err := runGraphCommand(t, dir, "--json", "--format", "tree")
	if err == nil {
		t.Fatal("graph --json --format=tree: got nil error, want a mutual-exclusion error")
	}
	if !strings.Contains(err.Error(), "json") || !strings.Contains(err.Error(), "format") {
		t.Errorf("error %q should name the conflicting flags", err)
	}
}
