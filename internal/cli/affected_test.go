package cli_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestAffectedLogsSummary(t *testing.T) {
	var logs, out bytes.Buffer
	require.NoError(t, cli.RunAffected(infoLogger(&logs), affectedWorkspace(), []string{"db/schema.sql"}, &out, false, true))
	assert.Contains(t, logs.String(), "computed affected projects", "missing the affected summary log")
	assert.Contains(t, logs.String(), "affected=", "summary should carry the affected field")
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
	require.NoError(t, cli.RunAffected(nil, affectedMixedWorkspace(), []string{"web/index.js"}, &out, false, false))
	assert.NotContains(t, out.String(), "@org/web", "unconfigured project @org/web should be omitted by default")
}

func TestAffectedAllIncludesUnconfiguredProjects(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunAffected(nil, affectedMixedWorkspace(), []string{"web/index.js"}, &out, false, true))
	assert.Contains(t, out.String(), "@org/web", "--all should report the affected unconfigured project @org/web")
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
	require.NoError(t, cli.RunAffected(nil, globalDepWorkspace(), []string{"Dockerfile"}, &out, false, false))

	text := out.String()
	for _, want := range []string{"api", "web"} {
		assert.Containsf(t, text, want, "a Dockerfile change should mark %q affected", want)
	}
}

func TestAffectedTextListsNames(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunAffected(nil, affectedWorkspace(), []string{"db/schema.sql"}, &out, false, true))

	text := out.String()
	for _, want := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		assert.Containsf(t, text, want, "text output missing %q", want)
	}
}

func TestAffectedJSONEmitsNames(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunAffected(nil, affectedWorkspace(), []string{"db/schema.sql"}, &out, true, true))

	var got []string
	require.NoErrorf(t, json.Unmarshal(out.Bytes(), &got), "output is not valid JSON\n%s", out.String())
	for _, want := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		assert.Containsf(t, got, want, "JSON output missing %q", want)
	}
}
