package project_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/project"
)

func TestReadGlobalDependenciesReturnsTheConfiguredGlobs(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("global_dependencies:\n  - Dockerfile\n  - .github/workflows/**\n")},
	}

	got, err := project.ReadGlobalDependencies(fsys)
	if err != nil {
		t.Fatalf("ReadGlobalDependencies: %v", err)
	}

	want := []string{"Dockerfile", ".github/workflows/**"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadGlobalDependencies = %v, want %v", got, want)
	}
}

func TestReadGlobalDependenciesReturnsGlobsAlongsideProjectKeys(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("name: root\nversion: 1.0.0\nglobal_dependencies:\n  - Dockerfile\n")},
	}

	got, err := project.ReadGlobalDependencies(fsys)
	if err != nil {
		t.Fatalf("ReadGlobalDependencies: %v", err)
	}

	want := []string{"Dockerfile"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadGlobalDependencies = %v, want %v", got, want)
	}
}

func TestReadGlobalDependenciesRejectsUnknownKey(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("global_dependencies:\n  - Dockerfile\nglobl_deps:\n  - x\n")},
	}

	_, err := project.ReadGlobalDependencies(fsys)
	if err == nil {
		t.Fatal("ReadGlobalDependencies() = nil error, want a ConfigError for the unknown key")
	}

	var configErr *project.ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("ReadGlobalDependencies() error = %v, want a *project.ConfigError", err)
	}
	if configErr.Path != "utilitas.yaml" {
		t.Errorf("ConfigError.Path = %q, want utilitas.yaml", configErr.Path)
	}
	if !strings.Contains(err.Error(), `unknown field "globl_deps"`) {
		t.Errorf("error %q should name the unknown field", err)
	}
}

func TestReadGlobalDependenciesReturnsNilWhenUnconfigured(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"no config file":         {},
		"config without the key": {"utilitas.yaml": &fstest.MapFile{Data: []byte("name: example\nversion: 1.0.0\n")}},
	}
	for name, fsys := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := project.ReadGlobalDependencies(fsys)
			if err != nil {
				t.Fatalf("ReadGlobalDependencies: %v", err)
			}
			if got != nil {
				t.Errorf("ReadGlobalDependencies = %v, want nil", got)
			}
		})
	}
}
