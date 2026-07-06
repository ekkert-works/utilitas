package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestOwnersLogsSummary(t *testing.T) {
	var logs, out bytes.Buffer
	if err := cli.RunOwners(infoLogger(&logs), ownersWorkspace(), "services/api/main.go", &out, false); err != nil {
		t.Fatalf("RunOwners: %v", err)
	}
	if !strings.Contains(logs.String(), "resolved owners") || !strings.Contains(logs.String(), "owners=") {
		t.Errorf("missing the owners summary log\n%s", logs.String())
	}
}

func ownersWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"CODEOWNERS": &fstest.MapFile{Data: []byte("*\t@org/default\n*.go\t@org/go-team\n")},
	}
}

func TestOwnersTextPrintsResolvedOwners(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunOwners(nil, ownersWorkspace(), "services/api/main.go", &out, false); err != nil {
		t.Fatalf("RunOwners: %v", err)
	}

	if !strings.Contains(out.String(), "@org/go-team") {
		t.Errorf("output should name the go-team owner\n%s", out.String())
	}
}

func TestOwnersResolvesFromGithubFallback(t *testing.T) {
	fsys := fstest.MapFS{
		".github/CODEOWNERS": &fstest.MapFile{Data: []byte("*\t@org/default\n*.go\t@org/go-team\n")},
	}

	var out bytes.Buffer
	if err := cli.RunOwners(nil, fsys, "services/api/main.go", &out, false); err != nil {
		t.Fatalf("RunOwners: %v", err)
	}

	if !strings.Contains(out.String(), "@org/go-team") {
		t.Errorf("owners should resolve from .github/CODEOWNERS when no root file exists\n%s", out.String())
	}
}

func TestOwnersRootTakesPrecedenceOverGithub(t *testing.T) {
	fsys := fstest.MapFS{
		"CODEOWNERS":         &fstest.MapFile{Data: []byte("*\t@org/root-team\n")},
		".github/CODEOWNERS": &fstest.MapFile{Data: []byte("*\t@org/github-team\n")},
	}

	var out bytes.Buffer
	if err := cli.RunOwners(nil, fsys, "README.md", &out, false); err != nil {
		t.Fatalf("RunOwners: %v", err)
	}

	if !strings.Contains(out.String(), "@org/root-team") || strings.Contains(out.String(), "@org/github-team") {
		t.Errorf("root CODEOWNERS should win over .github/CODEOWNERS when both exist\n%s", out.String())
	}
}

func TestOwnersJSONEmitsOwners(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunOwners(nil, ownersWorkspace(), "README.md", &out, true); err != nil {
		t.Fatalf("RunOwners: %v", err)
	}

	var got struct {
		Path   string   `json:"path"`
		Owners []string `json:"owners"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, out.String())
	}
	if got.Path != "README.md" || len(got.Owners) != 1 || got.Owners[0] != "@org/default" {
		t.Errorf("got %+v, want README.md owned by @org/default", got)
	}
}
