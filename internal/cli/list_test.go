package cli_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/project"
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

func TestListTextListsProjects(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunList(nil, workspace(), &stubStore{}, &out, false); err != nil {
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
	if err := cli.RunList(infoLogger(&logs), workspace(), &stubStore{}, &out, false); err != nil {
		t.Fatalf("RunList: %v", err)
	}
	if !strings.Contains(logs.String(), "listed projects") || !strings.Contains(logs.String(), "count=2") {
		t.Errorf("missing the list summary log\n%s", logs.String())
	}
}

func TestListReadsTheManifestWithoutScanning(t *testing.T) {
	store := &stubStore{
		projects: []project.Project{{Name: "cached-only", Language: project.Go, Root: "cached"}},
		found:    true,
	}
	var out bytes.Buffer

	if err := cli.RunList(nil, workspace(), store, &out, false); err != nil {
		t.Fatalf("RunList: %v", err)
	}

	text := out.String()
	if !strings.Contains(text, "cached-only") {
		t.Errorf("output did not use the cached manifest\n%s", text)
	}
	if strings.Contains(text, "@org/web") {
		t.Errorf("output scanned the workspace instead of reading the manifest\n%s", text)
	}
}

func TestListScansAndPopulatesAnEmptyManifest(t *testing.T) {
	store := &stubStore{}
	var out bytes.Buffer

	if err := cli.RunList(nil, workspace(), store, &out, false); err != nil {
		t.Fatalf("RunList: %v", err)
	}

	if !store.didSave {
		t.Fatal("RunList did not populate the manifest after scanning")
	}
	if len(store.saved) != 2 {
		t.Errorf("saved %d projects, want the 2 discovered", len(store.saved))
	}
}

func TestListJSONEmitsProjects(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunList(nil, workspace(), &stubStore{}, &out, true); err != nil {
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
