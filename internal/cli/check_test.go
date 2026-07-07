package cli_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"testing/fstest"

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
	if err == nil {
		t.Fatal("RunCheck() = nil error, want a non-nil error for dependency cycles")
	}
	for _, name := range []string{"example.com/a", "example.com/b", "example.com/x", "example.com/y"} {
		if !strings.Contains(out.String(), name) {
			t.Errorf("RunCheck output = %q, want it to name cycle member %s", out.String(), name)
		}
	}
	if !strings.Contains(out.String(), "cycle") {
		t.Errorf("RunCheck output = %q, want it to mention the cycles", out.String())
	}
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
	if err == nil {
		t.Fatal("RunCheck() = nil error, want a non-nil error for cycles and violations")
	}
	if !strings.Contains(out.String(), "dependency cycle") {
		t.Errorf("RunCheck output = %q, want it to report the cycle", out.String())
	}
	if !strings.Contains(out.String(), "constraint violation") {
		t.Errorf("RunCheck output = %q, want it to report the constraint violation", out.String())
	}
}

func TestRunCheckRejectsUnknownKeyInRootConfig(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml":     &fstest.MapFile{Data: []byte("global_dependencies:\n  - Dockerfile\nbogus: true\n")},
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
	}
	var out bytes.Buffer

	err := cli.RunCheck(nil, fsys, &out, false)
	if err == nil {
		t.Fatal("RunCheck() = nil error, want a ConfigError for the unknown root key")
	}
	var configErr *project.ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("RunCheck() error = %v, want a *project.ConfigError", err)
	}
	if configErr.Path != "utilitas.yaml" {
		t.Errorf("ConfigError.Path = %q, want utilitas.yaml", configErr.Path)
	}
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
	if err == nil {
		t.Fatal("RunCheck() = nil error, want a non-nil error for cycles and violations")
	}

	var got struct {
		Cycles     [][]string `json:"cycles"`
		Violations []struct {
			Source string `json:"source"`
			Target string `json:"target"`
			Reason string `json:"reason"`
		} `json:"violations"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\n%s", err, out.String())
	}
	if len(got.Cycles) == 0 {
		t.Errorf("JSON cycles = %#v, want at least one cycle", got.Cycles)
	}
	if len(got.Violations) == 0 {
		t.Errorf("JSON violations = %#v, want at least one violation", got.Violations)
	}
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

	if err := cli.RunCheck(nil, fsys, &out, false); err != nil {
		t.Fatalf("RunCheck() = %v, want success", err)
	}
	if !strings.Contains(strings.ToLower(out.String()), "no cycles or constraint violations") {
		t.Errorf("RunCheck output = %q, want it to report no cycles or violations", out.String())
	}
}

func TestRunCheckReportsSuccessWhenRulesSatisfied(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n  - source: \"libs/**\"\n    deny: [\"apps/**\"]\n")},
		"libs/auth/go.mod":        &fstest.MapFile{Data: []byte("module example.com/auth\n")},
		"libs/auth/utilitas.yaml": &fstest.MapFile{Data: []byte("name: auth\n")},
	}
	var out bytes.Buffer

	if err := cli.RunCheck(nil, fsys, &out, false); err != nil {
		t.Fatalf("RunCheck() = %v, want success", err)
	}
	if !strings.Contains(strings.ToLower(out.String()), "no cycles or constraint violations") {
		t.Errorf("RunCheck output = %q, want a success message", out.String())
	}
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
	if err == nil {
		t.Fatal("RunCheck() = nil error, want a non-nil error for a broken rule")
	}
	if !strings.Contains(out.String(), "auth") || !strings.Contains(out.String(), "web") {
		t.Errorf("RunCheck output = %q, want it to name the violating projects", out.String())
	}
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
	if err := cmd.Execute(); err != nil {
		t.Fatalf("check command: %v\nstderr:\n%s", err, stderr.String())
	}

	if !strings.Contains(stdout.String(), "no cycles or constraint violations") {
		t.Errorf("check output = %q, want a success message", stdout.String())
	}
}

func TestValidateCommandIsRemoved(t *testing.T) {
	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"validate", "--root", t.TempDir()})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("validate command: got nil error, want an unknown-command error")
	}
	if !strings.Contains(err.Error(), "unknown command") || !strings.Contains(err.Error(), "validate") {
		t.Errorf("error %q should report validate as an unknown command", err)
	}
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
	if err := cmd.Execute(); err == nil {
		t.Fatal("check --json with a cycle: got nil error, want a non-zero exit")
	}

	var got struct {
		Cycles [][]string `json:"cycles"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\n%s", err, stdout.String())
	}
	if len(got.Cycles) == 0 {
		t.Errorf("check --json cycles = %#v, want at least one cycle", got.Cycles)
	}
}
