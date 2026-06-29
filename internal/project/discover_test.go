package project_test

import (
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/project"
)

func TestDiscoversGoProjectFromGoMod(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod": &fstest.MapFile{
			Data: []byte("module github.com/org/repo/services/api\n\ngo 1.26\n"),
		},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "github.com/org/repo/services/api", Language: project.Go, Root: "services/api"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}
