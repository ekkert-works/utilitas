package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
)

// commitsReturning builds a CommitSource that yields the given commits for any
// range, so a presenter test can drive planning from a fixed commit list without
// git. With an explicit base the release plans that one shared range.
func commitsReturning(commits ...version.Commit) usecases.CommitSource {
	return usecases.CommitSource{
		Commits:              func(string) ([]version.Commit, error) { return commits, nil },
		MostRecentTag:        func() (string, bool, error) { return "", false, nil },
		MostRecentProjectTag: func(string) (string, bool, error) { return "", false, nil },
	}
}

func TestVersionLogsSummary(t *testing.T) {
	var logs, out bytes.Buffer
	require.NoError(t, cli.RunVersion(infoLogger(&logs), versionWorkspace(), "main", commitsReturning(), &out, false, false, nil))
	assert.Contains(t, logs.String(), "planned version changes", "missing the version summary log")
	assert.Contains(t, logs.String(), "entries=", "summary should carry the entry count")
}

func TestVersionWriteBumpsNodePackageJSON(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}
	writes := map[string]string{}
	writeConfig := func(path, content string) error {
		writes[path] = content
		return nil
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunVersion(nil, releaseNodeWorkspace(), "main", commitsReturning(commits...), &out, false, false, writeConfig))

	got, ok := writes["web/package.json"]
	require.Truef(t, ok, "web/package.json was not written; writes=%v", writes)
	assert.Contains(t, got, `"version": "1.1.0"`, "package.json version should be bumped to 1.1.0")
}

func TestVersionWriteBumpsPythonPyproject(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: svc feature", Files: []string{"svc/main.py"}}}
	writes := map[string]string{}
	writeConfig := func(path, content string) error {
		writes[path] = content
		return nil
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunVersion(nil, releasePythonWorkspace(), "main", commitsReturning(commits...), &out, false, false, writeConfig))

	got, ok := writes["svc/pyproject.toml"]
	require.Truef(t, ok, "svc/pyproject.toml was not written; writes=%v", writes)
	assert.Contains(t, got, `version = "1.1.0"`, "pyproject.toml version should be bumped to 1.1.0")
}

func versionWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
	}
}

// versionMixedWorkspace pairs a configured api with an unconfigured web, so a
// commit touching web is planned only under --all.
func versionMixedWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
		"web/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/web"}`)},
	}
}

func TestVersionDefaultsToConfiguredProjectsOnly(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"web/index.js"}}}

	var out bytes.Buffer
	require.NoError(t, cli.RunVersion(nil, versionMixedWorkspace(), "main", commitsReturning(commits...), &out, false, false, nil))
	assert.NotContains(t, out.String(), "@org/web", "unconfigured project @org/web should not be planned by default")
}

func TestVersionAllIncludesUnconfiguredProjects(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"web/index.js"}}}

	var out bytes.Buffer
	require.NoError(t, cli.RunVersion(nil, versionMixedWorkspace(), "main", commitsReturning(commits...), &out, false, true, nil))
	assert.Contains(t, out.String(), "@org/web", "--all should plan the unconfigured project @org/web")
}

func TestVersionCommandPrintsPlan(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}

	var out bytes.Buffer
	require.NoError(t, cli.RunVersion(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, nil))

	text := out.String()
	for _, want := range []string{"example.com/api", "1.0.0", "1.1.0", "minor"} {
		assert.Containsf(t, text, want, "plan output missing %q", want)
	}
}

func TestVersionCommandHonorsBreakingChangeFooter(t *testing.T) {
	commits := []version.Commit{
		{
			Subject: "feat: paginate lists",
			Body:    "BREAKING CHANGE: list endpoints now require a cursor.",
			Files:   []string{"api/main.go"},
		},
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunVersion(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, nil))

	text := out.String()
	for _, want := range []string{"2.0.0", "major"} {
		assert.Containsf(t, text, want, "a breaking footer should bump major; output missing %q", want)
	}
}

func TestVersionCommandJSON(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}

	var out bytes.Buffer
	require.NoError(t, cli.RunVersion(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, true, false, nil))

	var got []struct {
		Name    string `json:"name"`
		Bump    string `json:"bump"`
		Current string `json:"current"`
		Next    string `json:"next"`
	}
	require.NoErrorf(t, json.Unmarshal(out.Bytes(), &got), "output is not valid JSON\n%s", out.String())
	require.Len(t, got, 1)
	e := got[0]
	assert.Equal(t, "example.com/api", e.Name)
	assert.Equal(t, "minor", e.Bump)
	assert.Equal(t, "1.0.0", e.Current)
	assert.Equal(t, "1.1.0", e.Next)
}

// captureWrites returns a writeConfig that records each written file's content
// by path, so a test can assert what version --write persisted.
func captureWrites(writes map[string]string) func(path, content string) error {
	return func(path, content string) error {
		writes[path] = content
		return nil
	}
}

func TestVersionWriteRewritesReleasedProject(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}

	writes := map[string]string{}

	var out bytes.Buffer
	require.NoError(t, cli.RunVersion(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, captureWrites(writes)))

	got, ok := writes["api/utilitas.yaml"]
	require.Truef(t, ok, "api/utilitas.yaml was not written; writes=%v", writes)
	assert.Contains(t, got, "version: 1.1.0", "written utilitas.yaml should have the bumped version")
}

func TestVersionWithoutWriteLeavesFilesUnchanged(t *testing.T) {
	dir := t.TempDir()
	writeWorkspaceFile(t, dir, "api/go.mod", "module example.com/api\n")
	writeWorkspaceFile(t, dir, "api/utilitas.yaml", "version: 1.0.0\n")
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}

	var out bytes.Buffer
	require.NoError(t, cli.RunVersion(nil, os.DirFS(dir), "main", commitsReturning(commits...), &out, false, false, nil))

	got, ok := readWorkspaceFile(t, dir, "api/utilitas.yaml")
	require.True(t, ok, "api/utilitas.yaml should still exist")
	assert.Equal(t, "version: 1.0.0\n", got, "a preview run must not modify utilitas.yaml")
}

func TestVersionWriteWithoutReleasesWritesNothing(t *testing.T) {
	// A docs commit bumps nothing, so no project is released.
	commits := []version.Commit{{Subject: "docs: tidy the readme", Files: []string{"api/README.md"}}}

	writes := map[string]string{}

	var out bytes.Buffer
	require.NoError(t, cli.RunVersion(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, captureWrites(writes)))

	assert.Empty(t, writes, "no release means no write")
}

func TestVersionWriteAllSkipsUnconfiguredProject(t *testing.T) {
	// web has no utilitas.yaml; a feat touching it releases it under --all.
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}

	writes := map[string]string{}

	var out bytes.Buffer
	require.NoError(t, cli.RunVersion(nil, versionMixedWorkspace(), "main", commitsReturning(commits...), &out, false, true, captureWrites(writes)))

	assert.NotContains(t, writes, "web/utilitas.yaml", "--write must not create a utilitas.yaml for the unconfigured web")
}

func TestVersionWriteLogsSummary(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}

	var logs, out bytes.Buffer
	require.NoError(t, cli.RunVersion(infoLogger(&logs), versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, captureWrites(map[string]string{})))

	assert.Contains(t, logs.String(), "wrote versions", "missing the write summary log")
	assert.Contains(t, logs.String(), "files=1", "summary should count the written files")
}
