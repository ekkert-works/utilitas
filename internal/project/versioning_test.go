package project_test

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/project"
)

func TestReadVersioningModeReadsLockstep(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("name: root\nversioning: lockstep\n")},
	}

	got, err := project.ReadVersioningMode(fsys)
	if err != nil {
		t.Fatalf("ReadVersioningMode: %v", err)
	}
	if got != project.Lockstep {
		t.Errorf("ReadVersioningMode = %q, want %q", got, project.Lockstep)
	}
}

func TestReadVersioningModeRejectsUnknownValue(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("name: root\nversioning: synchronised\n")},
	}

	_, err := project.ReadVersioningMode(fsys)
	if err == nil {
		t.Fatal("ReadVersioningMode() = nil error, want a ConfigError for the unknown value")
	}

	var configErr *project.ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("ReadVersioningMode() error = %v, want a *project.ConfigError", err)
	}
	if configErr.Path != "utilitas.yaml" {
		t.Errorf("ConfigError.Path = %q, want utilitas.yaml", configErr.Path)
	}
	for _, want := range []string{"synchronised", "independent", "lockstep"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q should name %q", err, want)
		}
	}
}

func TestReadVersioningModeDefaultsToIndependent(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"no config file":         {},
		"config without the key": {"utilitas.yaml": &fstest.MapFile{Data: []byte("name: root\nversion: 1.0.0\n")}},
	}
	for name, fsys := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := project.ReadVersioningMode(fsys)
			if err != nil {
				t.Fatalf("ReadVersioningMode: %v", err)
			}
			if got != project.Independent {
				t.Errorf("ReadVersioningMode = %q, want %q", got, project.Independent)
			}
		})
	}
}
