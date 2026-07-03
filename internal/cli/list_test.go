package cli_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/cli"
)

func infoLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
}

func workspace() fstest.MapFS {
	return fstest.MapFS{
		"services/api/go.mod": &fstest.MapFile{Data: []byte("module github.com/org/repo/services/api\n")},
		"web/package.json":    &fstest.MapFile{Data: []byte(`{"name":"@org/web"}`)},
	}
}

// mixedWorkspace pairs a project that opts in with a utilitas.yaml with one that
// is discovered from its manifest alone.
func mixedWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
		"web/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/web"}`)},
	}
}

func TestListDefaultsToConfiguredProjectsOnly(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunList(nil, mixedWorkspace(), &out, false, false); err != nil {
		t.Fatalf("RunList: %v", err)
	}

	text := out.String()
	if !strings.Contains(text, "api") {
		t.Errorf("configured project api should be listed\n%s", text)
	}
	if strings.Contains(text, "@org/web") {
		t.Errorf("unconfigured project @org/web should be omitted by default\n%s", text)
	}
}

func TestListAllIncludesUnconfiguredProjects(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunList(nil, mixedWorkspace(), &out, false, true); err != nil {
		t.Fatalf("RunList: %v", err)
	}

	text := out.String()
	for _, want := range []string{"api", "@org/web"} {
		if !strings.Contains(text, want) {
			t.Errorf("--all output missing %q\n%s", want, text)
		}
	}
}

func TestListTextListsProjects(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunList(nil, workspace(), &out, false, true); err != nil {
		t.Fatalf("RunList: %v", err)
	}

	text := out.String()
	for _, want := range []string{"github.com/org/repo/services/api", "services/api", "@org/web", "web"} {
		if !strings.Contains(text, want) {
			t.Errorf("text output missing %q\n%s", want, text)
		}
	}
}

func TestListLogsSummary(t *testing.T) {
	var logs, out bytes.Buffer
	if err := cli.RunList(infoLogger(&logs), workspace(), &out, false, true); err != nil {
		t.Fatalf("RunList: %v", err)
	}
	if !strings.Contains(logs.String(), "listed projects") || !strings.Contains(logs.String(), "count=2") {
		t.Errorf("missing the list summary log\n%s", logs.String())
	}
}

func TestListJSONEmitsProjects(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunList(nil, workspace(), &out, true, true); err != nil {
		t.Fatalf("RunList: %v", err)
	}

	var got []struct {
		Name     string `json:"name"`
		Language string `json:"language"`
		Root     string `json:"root"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, out.String())
	}
	if len(got) != 2 {
		t.Fatalf("got %d projects, want 2", len(got))
	}
	first := got[0]
	if first.Name != "github.com/org/repo/services/api" || first.Language != "go" || first.Root != "services/api" {
		t.Errorf("first project = %+v", first)
	}
}
