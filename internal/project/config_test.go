package project_test

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/project"
)

func TestUnknownKeyInProjectConfigIsRejected(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module github.com/org/repo/services/api\n")},
		"services/api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\ntask:\n  build: go build\n")},
	}

	_, err := project.Discover(fsys)
	if err == nil {
		t.Fatal("Discover() = nil error, want a ConfigError for the unknown key")
	}

	var configErr *project.ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("Discover() error = %v, want a *project.ConfigError", err)
	}
	if configErr.Path != "services/api/utilitas.yaml" {
		t.Errorf("ConfigError.Path = %q, want the config file path", configErr.Path)
	}
	if !strings.Contains(err.Error(), `unknown field "task"`) {
		t.Errorf("error %q should name the unknown field", err)
	}
}

func TestRootConfigCombinesProjectKeysAndGlobalDependencies(t *testing.T) {
	fsys := fstest.MapFS{
		"go.mod":        &fstest.MapFile{Data: []byte("module example.com/root\n")},
		"utilitas.yaml": &fstest.MapFile{Data: []byte("name: root\nglobal_dependencies:\n  - Dockerfile\n")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover() = %v, want the root project with global_dependencies to parse", err)
	}
	if len(projects) != 1 || projects[0].Name != "root" {
		t.Fatalf("Discover() = %#v, want a single project named root", projects)
	}
}

func TestGlobalDependenciesInNonRootConfigIsRejected(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"services/api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\nglobal_dependencies:\n  - Dockerfile\n")},
	}

	_, err := project.Discover(fsys)
	if err == nil {
		t.Fatal("Discover() = nil error, want a ConfigError for global_dependencies outside the root")
	}

	var configErr *project.ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("Discover() error = %v, want a *project.ConfigError", err)
	}
	if configErr.Path != "services/api/utilitas.yaml" {
		t.Errorf("ConfigError.Path = %q, want the config file path", configErr.Path)
	}
	if !strings.Contains(err.Error(), "global_dependencies") || !strings.Contains(err.Error(), "root") {
		t.Errorf("error %q should explain global_dependencies is root-only", err)
	}
}

func TestCacheInNonRootConfigIsRejected(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"services/api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\ncache:\n  max_size: 1GiB\n")},
	}

	_, err := project.Discover(fsys)
	if err == nil {
		t.Fatal("Discover() = nil error, want a ConfigError for cache outside the root")
	}

	var configErr *project.ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("Discover() error = %v, want a *project.ConfigError", err)
	}
	if configErr.Path != "services/api/utilitas.yaml" {
		t.Errorf("ConfigError.Path = %q, want the config file path", configErr.Path)
	}
	if !strings.Contains(err.Error(), "cache") || !strings.Contains(err.Error(), "root") {
		t.Errorf("error %q should explain cache is root-only", err)
	}
}

func TestBlankDependsOnEntryIsRejected(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"services/api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\ndepends_on:\n  - \"\"\n")},
	}

	_, err := project.Discover(fsys)
	if err == nil {
		t.Fatal("Discover() = nil error, want a ConfigError for a blank depends_on entry")
	}

	var configErr *project.ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("Discover() error = %v, want a *project.ConfigError", err)
	}
	if configErr.Path != "services/api/utilitas.yaml" {
		t.Errorf("ConfigError.Path = %q, want the config file path", configErr.Path)
	}
	if !strings.Contains(err.Error(), "depends_on") {
		t.Errorf("error %q should mention depends_on", err)
	}
}
