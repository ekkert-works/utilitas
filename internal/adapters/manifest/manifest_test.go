package manifest_test

import (
	"os"
	"path/filepath"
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

func TestSaveCreatesDirectoryWhenAbsent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".utilitas")
	store := manifest.New(dir)

	if err := store.Save([]project.Project{{Name: "api", Root: "api"}}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("store directory not created: %v", err)
	}
}

func TestSaveOverwritesPreviousManifest(t *testing.T) {
	store := manifest.New(t.TempDir())
	if err := store.Save([]project.Project{{Name: "old", Root: "old"}}); err != nil {
		t.Fatalf("first Save: %v", err)
	}
	want := []project.Project{{Name: "new", Root: "new"}}

	if err := store.Save(want); err != nil {
		t.Fatalf("second Save: %v", err)
	}

	got, found := store.Load()
	if !found {
		t.Fatal("Load reported a miss after Save")
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load = %+v, want %+v", got, want)
	}
}

func TestLoadTreatsCorruptManifestAsMiss(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := manifest.New(dir)

	if _, found := store.Load(); found {
		t.Fatal("Load reported found on a corrupt manifest")
	}
}
