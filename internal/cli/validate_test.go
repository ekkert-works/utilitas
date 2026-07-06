package cli_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/project"
)

func TestRunValidateReportsSuccessForValidWorkspace(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
	}
	var out bytes.Buffer

	if err := cli.RunValidate(nil, fsys, &out); err != nil {
		t.Fatalf("RunValidate() = %v, want success", err)
	}

	if !strings.Contains(out.String(), "1") || !strings.Contains(strings.ToLower(out.String()), "valid") {
		t.Errorf("RunValidate output = %q, want it to report 1 valid project", out.String())
	}
}

func TestRunValidateRejectsUnknownKeyInRootConfig(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml":     &fstest.MapFile{Data: []byte("global_dependencies:\n  - Dockerfile\nbogus: true\n")},
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
	}
	var out bytes.Buffer

	err := cli.RunValidate(nil, fsys, &out)
	if err == nil {
		t.Fatal("RunValidate() = nil error, want a ConfigError for the unknown root key")
	}

	var configErr *project.ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("RunValidate() error = %v, want a *project.ConfigError", err)
	}
	if configErr.Path != "utilitas.yaml" {
		t.Errorf("ConfigError.Path = %q, want utilitas.yaml", configErr.Path)
	}
}

func TestRunValidateSurfacesUnknownDependsOnTarget(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\ndepends_on:\n  - typo-service\n")},
	}
	var out bytes.Buffer

	err := cli.RunValidate(nil, fsys, &out)
	if err == nil {
		t.Fatal("RunValidate() = nil error, want an error for the unknown depends_on target")
	}
	if !strings.Contains(err.Error(), "typo-service") {
		t.Errorf("error %q should name the unknown dependency", err)
	}
}

func TestValidateCommandAcceptsAValidWorkspace(t *testing.T) {
	dir := t.TempDir()
	writeRepoFile(t, dir, "go.mod", "module example.com/thing\n\ngo 1.21\n")
	writeRepoFile(t, dir, "utilitas.yaml", "version: 1.0.0\n")

	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"validate", "--root", dir})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("validate command: %v\nstderr:\n%s", err, stderr.String())
	}

	if !strings.Contains(stdout.String(), "valid") {
		t.Errorf("validate output = %q, want a success message", stdout.String())
	}
}
