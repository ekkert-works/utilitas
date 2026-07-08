package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"testing/fstest"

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
	if err := cli.RunVersion(infoLogger(&logs), versionWorkspace(), "main", commitsReturning(), &out, false, false, nil); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}
	if !strings.Contains(logs.String(), "planned version changes") || !strings.Contains(logs.String(), "entries=") {
		t.Errorf("missing the version summary log\n%s", logs.String())
	}
}

func TestVersionWriteBumpsNodePackageJSON(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}
	writes := map[string]string{}
	writeConfig := func(path, content string) error {
		writes[path] = content
		return nil
	}

	var out bytes.Buffer
	if err := cli.RunVersion(nil, releaseNodeWorkspace(), "main", commitsReturning(commits...), &out, false, false, writeConfig); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}

	got, ok := writes["web/package.json"]
	if !ok {
		t.Fatalf("web/package.json was not written; writes=%v", writes)
	}
	if !strings.Contains(got, `"version": "1.1.0"`) {
		t.Errorf("package.json version not bumped to 1.1.0:\n%s", got)
	}
}

func TestVersionWriteBumpsPythonPyproject(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: svc feature", Files: []string{"svc/main.py"}}}
	writes := map[string]string{}
	writeConfig := func(path, content string) error {
		writes[path] = content
		return nil
	}

	var out bytes.Buffer
	if err := cli.RunVersion(nil, releasePythonWorkspace(), "main", commitsReturning(commits...), &out, false, false, writeConfig); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}

	got, ok := writes["svc/pyproject.toml"]
	if !ok {
		t.Fatalf("svc/pyproject.toml was not written; writes=%v", writes)
	}
	if !strings.Contains(got, `version = "1.1.0"`) {
		t.Errorf("pyproject.toml version not bumped to 1.1.0:\n%s", got)
	}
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
	if err := cli.RunVersion(nil, versionMixedWorkspace(), "main", commitsReturning(commits...), &out, false, false, nil); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}
	if strings.Contains(out.String(), "@org/web") {
		t.Errorf("unconfigured project @org/web should not be planned by default\n%s", out.String())
	}
}

func TestVersionAllIncludesUnconfiguredProjects(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"web/index.js"}}}

	var out bytes.Buffer
	if err := cli.RunVersion(nil, versionMixedWorkspace(), "main", commitsReturning(commits...), &out, false, true, nil); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}
	if !strings.Contains(out.String(), "@org/web") {
		t.Errorf("--all should plan the unconfigured project @org/web\n%s", out.String())
	}
}

func TestVersionCommandPrintsPlan(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}

	var out bytes.Buffer
	if err := cli.RunVersion(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, nil); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}

	text := out.String()
	for _, want := range []string{"example.com/api", "1.0.0", "1.1.0", "minor"} {
		if !strings.Contains(text, want) {
			t.Errorf("plan output missing %q\n%s", want, text)
		}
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
	if err := cli.RunVersion(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, nil); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}

	text := out.String()
	for _, want := range []string{"2.0.0", "major"} {
		if !strings.Contains(text, want) {
			t.Errorf("a breaking footer should bump major; output missing %q\n%s", want, text)
		}
	}
}

func TestVersionCommandJSON(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}

	var out bytes.Buffer
	if err := cli.RunVersion(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, true, false, nil); err != nil {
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
	if err := cli.RunVersion(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, captureWrites(writes)); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}

	got, ok := writes["api/utilitas.yaml"]
	if !ok {
		t.Fatalf("api/utilitas.yaml was not written; writes=%v", writes)
	}
	if !strings.Contains(got, "version: 1.1.0") {
		t.Errorf("written utilitas.yaml missing the bumped version:\n%s", got)
	}
}

func TestVersionWithoutWriteLeavesFilesUnchanged(t *testing.T) {
	dir := t.TempDir()
	writeWorkspaceFile(t, dir, "api/go.mod", "module example.com/api\n")
	writeWorkspaceFile(t, dir, "api/utilitas.yaml", "version: 1.0.0\n")
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}

	var out bytes.Buffer
	if err := cli.RunVersion(nil, os.DirFS(dir), "main", commitsReturning(commits...), &out, false, false, nil); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}

	got, ok := readWorkspaceFile(t, dir, "api/utilitas.yaml")
	if !ok {
		t.Fatal("api/utilitas.yaml should still exist")
	}
	if got != "version: 1.0.0\n" {
		t.Errorf("a preview run must not modify utilitas.yaml:\n%s", got)
	}
}

func TestVersionWriteWithoutReleasesWritesNothing(t *testing.T) {
	// A docs commit bumps nothing, so no project is released.
	commits := []version.Commit{{Subject: "docs: tidy the readme", Files: []string{"api/README.md"}}}

	writes := map[string]string{}

	var out bytes.Buffer
	if err := cli.RunVersion(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, captureWrites(writes)); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}

	if len(writes) != 0 {
		t.Errorf("no release means no write, got %v", writes)
	}
}

func TestVersionWriteAllSkipsUnconfiguredProject(t *testing.T) {
	// web has no utilitas.yaml; a feat touching it releases it under --all.
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}

	writes := map[string]string{}

	var out bytes.Buffer
	if err := cli.RunVersion(nil, versionMixedWorkspace(), "main", commitsReturning(commits...), &out, false, true, captureWrites(writes)); err != nil {
		t.Fatalf("RunVersion: %v", err)
	}

	if _, ok := writes["web/utilitas.yaml"]; ok {
		t.Errorf("--write must not create a utilitas.yaml for the unconfigured web; writes=%v", writes)
	}
}

func TestVersionWriteLogsSummary(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}

	var logs, out bytes.Buffer
	err := cli.RunVersion(infoLogger(&logs), versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, captureWrites(map[string]string{}))
	if err != nil {
		t.Fatalf("RunVersion: %v", err)
	}

	if !strings.Contains(logs.String(), "wrote versions") || !strings.Contains(logs.String(), "files=1") {
		t.Errorf("missing the write summary log\n%s", logs.String())
	}
}
