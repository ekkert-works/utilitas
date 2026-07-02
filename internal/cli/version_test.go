package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/version"
)

func TestVersionLogsSummary(t *testing.T) {
	var logs, out bytes.Buffer
	if err := cli.RunVersion(infoLogger(&logs), versionWorkspace(), &stubStore{}, []version.Commit{}, &out, false); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}
	if !strings.Contains(logs.String(), "planned version changes") || !strings.Contains(logs.String(), "entries=") {
		t.Errorf("missing the version summary log\n%s", logs.String())
	}
}

func versionWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
	}
}

func TestVersionCommandPrintsPlan(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}

	var out bytes.Buffer
	if err := cli.RunVersion(nil,versionWorkspace(), &stubStore{}, commits, &out, false); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}

	text := out.String()
	for _, want := range []string{"example.com/api", "1.0.0", "1.1.0", "minor"} {
		if !strings.Contains(text, want) {
			t.Errorf("plan output missing %q\n%s", want, text)
		}
	}
}

func TestVersionCommandJSON(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}

	var out bytes.Buffer
	if err := cli.RunVersion(nil,versionWorkspace(), &stubStore{}, commits, &out, true); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}

	var got []struct {
		Name    string `json:"name"`
		Bump    string `json:"bump"`
		Current string `json:"current"`
		Next    string `json:"next"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, out.String())
	}
	if len(got) != 1 {
		t.Fatalf("got %d entries, want 1", len(got))
	}
	e := got[0]
	if e.Name != "example.com/api" || e.Bump != "minor" || e.Current != "1.0.0" || e.Next != "1.1.0" {
		t.Errorf("entry = %+v, want api minor 1.0.0->1.1.0", e)
	}
}
