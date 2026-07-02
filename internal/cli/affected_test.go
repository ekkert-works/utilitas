package cli_test

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestAffectedLogsSummary(t *testing.T) {
	var logs, out bytes.Buffer
	if err := cli.RunAffected(infoLogger(&logs), affectedWorkspace(), &stubStore{}, []string{"db/schema.sql"}, &out, false); err != nil {
		t.Fatalf("RunAffected: %v", err)
	}
	if !strings.Contains(logs.String(), "computed affected projects") || !strings.Contains(logs.String(), "affected=") {
		t.Errorf("missing the affected summary log\n%s", logs.String())
	}
}

func affectedWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"db/go.mod":  &fstest.MapFile{Data: []byte("module example.com/db\n")},
		"api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n\nrequire example.com/db v0.0.0\n")},
		"web/go.mod": &fstest.MapFile{Data: []byte("module example.com/web\n\nrequire example.com/api v0.0.0\n")},
	}
}

func TestAffectedTextListsNames(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunAffected(nil,affectedWorkspace(), &stubStore{}, []string{"db/schema.sql"}, &out, false); err != nil {
		t.Fatalf("RunAffected: %v", err)
	}

	text := out.String()
	for _, want := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		if !strings.Contains(text, want) {
			t.Errorf("text output missing %q\n%s", want, text)
		}
	}
}

func TestAffectedJSONEmitsNames(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunAffected(nil,affectedWorkspace(), &stubStore{}, []string{"db/schema.sql"}, &out, true); err != nil {
		t.Fatalf("RunAffected: %v", err)
	}

	var got []string
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, out.String())
	}
	for _, want := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		if !slices.Contains(got, want) {
			t.Errorf("JSON output %v missing %q", got, want)
		}
	}
}
