package project_test

import (
	"reflect"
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
