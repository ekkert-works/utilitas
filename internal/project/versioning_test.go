package project_test

import (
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
