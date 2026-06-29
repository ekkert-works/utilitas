package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/cli"
)

func workspace() fstest.MapFS {
	return fstest.MapFS{
		"services/api/go.mod": &fstest.MapFile{Data: []byte("module github.com/org/repo/services/api\n")},
		"web/package.json":    &fstest.MapFile{Data: []byte(`{"name":"@org/web"}`)},
	}
}

func TestListTextListsProjects(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunList(workspace(), &out, false); err != nil {
		t.Fatalf("RunList: %v", err)
	}

	text := out.String()
	for _, want := range []string{"github.com/org/repo/services/api", "services/api", "@org/web", "web"} {
		if !strings.Contains(text, want) {
			t.Errorf("text output missing %q\n%s", want, text)
		}
	}
}

func TestListJSONEmitsProjects(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunList(workspace(), &out, true); err != nil {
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
