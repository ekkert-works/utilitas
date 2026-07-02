package manifest_test

import (
	"reflect"
	"testing"

	"github.com/ekkert/utilitas/internal/adapters/manifest"
	"github.com/ekkert/utilitas/internal/project"
)

func TestLoadReportsNotFoundWhenNoManifest(t *testing.T) {
	store := manifest.New(t.TempDir())

	_, found := store.Load()

	if found {
		t.Fatal("Load reported found on an empty directory")
	}
}

func TestSaveThenLoadRoundTripsProjects(t *testing.T) {
	store := manifest.New(t.TempDir())
	want := []project.Project{
		{Name: "api", Language: project.Go, Root: "api", ManifestName: "example.com/api"},
		{
			Name:         "web",
			Language:     project.Node,
			Root:         "web",
			ManifestName: "web",
			Version:      "1.2.0",
			DependsOn:    []string{"api"},
			Tasks:        map[string]string{"build": "npm run build"},
			Configured:   true,
		},
	}

	if err := store.Save(want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, found := store.Load()

	if !found {
		t.Fatal("Load reported a miss after Save")
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load = %+v, want %+v", got, want)
	}
}
