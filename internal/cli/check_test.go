package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/project"
)

func TestRunCheckListsEveryCycleAndFails(t *testing.T) {
	fsys := fstest.MapFS{
		// cycle 1: a <-> b
		"a/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/b\n")},
		"b/go.mod":        &fstest.MapFile{Data: []byte("module example.com/b\n")},
		"b/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/a\n")},
		// cycle 2: x <-> y
		"x/go.mod":        &fstest.MapFile{Data: []byte("module example.com/x\n")},
		"x/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/y\n")},
		"y/go.mod":        &fstest.MapFile{Data: []byte("module example.com/y\n")},
		"y/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/x\n")},
	}
	var out bytes.Buffer

	err := cli.RunCheck(nil, fsys, &out, false)
	require.Error(t, err, "dependency cycles should error")
	for _, name := range []string{"example.com/a", "example.com/b", "example.com/x", "example.com/y"} {
		assert.Containsf(t, out.String(), name, "output should name cycle member %s", name)
	}
	assert.Contains(t, out.String(), "cycle", "output should mention the cycles")
}

func TestRunCheckReportsCyclesAndViolationsTogether(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n  - source: \"libs/**\"\n    deny: [\"apps/**\"]\n")},
		"libs/auth/go.mod":        &fstest.MapFile{Data: []byte("module example.com/auth\n")},
		"libs/auth/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/web\n")},
		// web <-> api is a cycle, and auth -> web breaks the libs -> apps rule.
		"apps/web/go.mod":        &fstest.MapFile{Data: []byte("module example.com/web\n")},
		"apps/web/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/api\n")},
		"apps/api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"apps/api/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/web\n")},
	}
	var out bytes.Buffer

	err := cli.RunCheck(nil, fsys, &out, false)
	require.Error(t, err, "cycles and violations should error")
	assert.Contains(t, out.String(), "dependency cycle", "output should report the cycle")
	assert.Contains(t, out.String(), "constraint violation", "output should report the constraint violation")
}

func TestRunCheckRejectsUnknownKeyInRootConfig(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml":     &fstest.MapFile{Data: []byte("global_dependencies:\n  - Dockerfile\nbogus: true\n")},
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
	}
	var out bytes.Buffer

	err := cli.RunCheck(nil, fsys, &out, false)
	require.Error(t, err, "an unknown root key should be a ConfigError")
	var configErr *project.ConfigError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "utilitas.yaml", configErr.Path)
}

func TestRunCheckJSONEmitsCyclesAndViolations(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n  - source: \"libs/**\"\n    deny: [\"apps/**\"]\n")},
		"libs/auth/go.mod":        &fstest.MapFile{Data: []byte("module example.com/auth\n")},
		"libs/auth/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/web\n")},
		"apps/web/go.mod":         &fstest.MapFile{Data: []byte("module example.com/web\n")},
		"apps/web/utilitas.yaml":  &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/api\n")},
		"apps/api/go.mod":         &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"apps/api/utilitas.yaml":  &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/web\n")},
	}
	var out bytes.Buffer

	err := cli.RunCheck(nil, fsys, &out, true)
	require.Error(t, err, "cycles and violations should error")

	var got struct {
		Cycles     [][]string `json:"cycles"`
		Violations []struct {
			Source string `json:"source"`
			Target string `json:"target"`
			Reason string `json:"reason"`
		} `json:"violations"`
	}
	require.NoErrorf(t, json.Unmarshal(out.Bytes(), &got), "stdout is not valid JSON\n%s", out.String())
	assert.NotEmpty(t, got.Cycles, "want at least one cycle")
	assert.NotEmpty(t, got.Violations, "want at least one violation")
}

func TestRunCheckSucceedsOnCleanWorkspace(t *testing.T) {
	// web -> api is an acyclic edge, so the success line confirms cycles were
	// checked and none were found.
	fsys := fstest.MapFS{
		"web/go.mod":        &fstest.MapFile{Data: []byte("module example.com/web\n\nrequire example.com/api v0.0.0\n")},
		"web/utilitas.yaml": &fstest.MapFile{Data: []byte("name: web\n")},
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
	}
	var out bytes.Buffer

	require.NoError(t, cli.RunCheck(nil, fsys, &out, false))
	assert.Contains(t, strings.ToLower(out.String()), "no cycles or constraint violations", "should report no cycles or violations")
}

func TestRunCheckReportsSuccessWhenRulesSatisfied(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n  - source: \"libs/**\"\n    deny: [\"apps/**\"]\n")},
		"libs/auth/go.mod":        &fstest.MapFile{Data: []byte("module example.com/auth\n")},
		"libs/auth/utilitas.yaml": &fstest.MapFile{Data: []byte("name: auth\n")},
	}
	var out bytes.Buffer

	require.NoError(t, cli.RunCheck(nil, fsys, &out, false))
	assert.Contains(t, strings.ToLower(out.String()), "no cycles or constraint violations", "should report a success message")
}

func TestRunCheckListsViolationsAndFails(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n  - source: \"libs/**\"\n    deny: [\"apps/**\"]\n")},
		"libs/auth/go.mod":        &fstest.MapFile{Data: []byte("module example.com/auth\n")},
		"libs/auth/utilitas.yaml": &fstest.MapFile{Data: []byte("name: auth\ndepends_on:\n  - web\n")},
		"apps/web/go.mod":         &fstest.MapFile{Data: []byte("module example.com/web\n")},
		"apps/web/utilitas.yaml":  &fstest.MapFile{Data: []byte("name: web\n")},
	}
	var out bytes.Buffer

	err := cli.RunCheck(nil, fsys, &out, false)
	require.Error(t, err, "a broken rule should error")
	assert.Contains(t, out.String(), "auth", "output should name the violating source project")
	assert.Contains(t, out.String(), "web", "output should name the violating target project")
}

func TestCheckCommandRunsAgainstAWorkspace(t *testing.T) {
	dir := t.TempDir()
	writeRepoFile(t, dir, "utilitas.yaml", "dependency_constraints:\n  - source: \"libs/**\"\n    deny: [\"apps/**\"]\n")
	writeRepoFile(t, dir, "libs/auth/go.mod", "module example.com/auth\n\ngo 1.21\n")
	writeRepoFile(t, dir, "libs/auth/utilitas.yaml", "name: auth\n")

	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"check", "--root", dir})
	require.NoErrorf(t, cmd.Execute(), "check command\nstderr:\n%s", stderr.String())

	assert.Contains(t, stdout.String(), "no cycles or constraint violations", "should report a success message")
}

func TestValidateCommandIsRemoved(t *testing.T) {
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"validate", "--root", t.TempDir()})

	err := cmd.Execute()
	require.Error(t, err, "validate should be an unknown command")
	assert.ErrorContains(t, err, "unknown command", "error should report an unknown command")
	assert.ErrorContains(t, err, "validate", "error should name validate")
}

func TestCheckCommandJSONReportsCycles(t *testing.T) {
	dir := t.TempDir()
	writeRepoFile(t, dir, "a/go.mod", "module example.com/a\n\ngo 1.21\n")
	writeRepoFile(t, dir, "a/utilitas.yaml", "depends_on:\n  - example.com/b\n")
	writeRepoFile(t, dir, "b/go.mod", "module example.com/b\n\ngo 1.21\n")
	writeRepoFile(t, dir, "b/utilitas.yaml", "depends_on:\n  - example.com/a\n")

	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"check", "--root", dir, "--json"})
	require.Error(t, cmd.Execute(), "check --json with a cycle should exit non-zero")

	var got struct {
		Cycles [][]string `json:"cycles"`
	}
	require.NoErrorf(t, json.Unmarshal(stdout.Bytes(), &got), "stdout is not valid JSON\n%s", stdout.String())
	assert.NotEmpty(t, got.Cycles, "want at least one cycle")
}
