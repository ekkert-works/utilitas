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
	if err := cli.RunAffected(infoLogger(&logs), affectedWorkspace(), []string{"db/schema.sql"}, &out, false, true); err != nil {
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

// affectedMixedWorkspace pairs a configured project with an unconfigured one, so
// a change in the unconfigured project surfaces only under --all.
func affectedMixedWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
		"web/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/web"}`)},
	}
}

func TestAffectedDefaultsToConfiguredProjectsOnly(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunAffected(nil, affectedMixedWorkspace(), []string{"web/index.js"}, &out, false, false); err != nil {
		t.Fatalf("RunAffected: %v", err)
	}
	if strings.Contains(out.String(), "@org/web") {
		t.Errorf("unconfigured project @org/web should be omitted by default\n%s", out.String())
	}
}

func TestAffectedAllIncludesUnconfiguredProjects(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunAffected(nil, affectedMixedWorkspace(), []string{"web/index.js"}, &out, false, true); err != nil {
		t.Fatalf("RunAffected: %v", err)
	}
	if !strings.Contains(out.String(), "@org/web") {
		t.Errorf("--all should report the affected unconfigured project @org/web\n%s", out.String())
	}
}

// globalDepWorkspace declares a root global_dependencies glob over two
// independent projects, so a change to the shared file affects both.
func globalDepWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"utilitas.yaml":     &fstest.MapFile{Data: []byte("global_dependencies:\n  - Dockerfile\n")},
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
		"web/go.mod":        &fstest.MapFile{Data: []byte("module example.com/web\n")},
		"web/utilitas.yaml": &fstest.MapFile{Data: []byte("name: web\n")},
	}
}

func TestAffectedIncludesEveryProjectOnGlobalDependencyChange(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunAffected(nil, globalDepWorkspace(), []string{"Dockerfile"}, &out, false, false); err != nil {
		t.Fatalf("RunAffected: %v", err)
	}

	text := out.String()
	for _, want := range []string{"api", "web"} {
		if !strings.Contains(text, want) {
			t.Errorf("a Dockerfile change should mark %q affected\n%s", want, text)
		}
	}
}

func TestAffectedTextListsNames(t *testing.T) {
	var out bytes.Buffer
	if err := cli.RunAffected(nil, affectedWorkspace(), []string{"db/schema.sql"}, &out, false, true); err != nil {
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
	if err := cli.RunAffected(nil, affectedWorkspace(), []string{"db/schema.sql"}, &out, true, true); err != nil {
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
