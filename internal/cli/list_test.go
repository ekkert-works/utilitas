package cli_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.NoError(t, cli.RunList(nil, mixedWorkspace(), &out, false, false))

	text := out.String()
	assert.Contains(t, text, "api", "configured project api should be listed")
	assert.NotContains(t, text, "@org/web", "unconfigured project @org/web should be omitted by default")
}

func TestListAllIncludesUnconfiguredProjects(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunList(nil, mixedWorkspace(), &out, false, true))

	text := out.String()
	for _, want := range []string{"api", "@org/web"} {
		assert.Containsf(t, text, want, "--all output missing %q", want)
	}
}

func TestListTextListsProjects(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunList(nil, workspace(), &out, false, true))

	text := out.String()
	for _, want := range []string{"github.com/org/repo/services/api", "services/api", "@org/web", "web"} {
		assert.Containsf(t, text, want, "text output missing %q", want)
	}
}

func TestListLogsSummary(t *testing.T) {
	var logs, out bytes.Buffer
	require.NoError(t, cli.RunList(infoLogger(&logs), workspace(), &out, false, true))
	assert.Contains(t, logs.String(), "listed projects", "missing the list summary log")
	assert.Contains(t, logs.String(), "count=2", "summary should carry the project count")
}

func TestListJSONEmitsProjects(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, cli.RunList(nil, workspace(), &out, true, true))

	var got []struct {
		Name     string `json:"name"`
		Language string `json:"language"`
		Root     string `json:"root"`
	}
	require.NoErrorf(t, json.Unmarshal(out.Bytes(), &got), "output is not valid JSON\n%s", out.String())
	require.Len(t, got, 2)
	first := got[0]
	assert.Equal(t, "github.com/org/repo/services/api", first.Name)
	assert.Equal(t, "go", first.Language)
	assert.Equal(t, "services/api", first.Root)
}
