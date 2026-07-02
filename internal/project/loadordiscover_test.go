package project_test

import (
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/project"
)

// fakeStore is a ManifestStore that records what it was asked to save.
type fakeStore struct {
	loaded  []project.Project
	found   bool
	saved   []project.Project
	didSave bool
}

func (f *fakeStore) Load() ([]project.Project, bool) { return f.loaded, f.found }

func (f *fakeStore) Save(projects []project.Project) error {
	f.saved = projects
	f.didSave = true
	return nil
}

func TestLoadOrDiscoverReturnsStoredListWithoutScanning(t *testing.T) {
	stored := []project.Project{{Name: "api", Root: "api", ManifestName: "example.com/api"}}
	store := &fakeStore{loaded: stored, found: true}
	// A workspace that would discover a different project, to prove no scan happens.
	fsys := fstest.MapFS{
		"web/package.json": &fstest.MapFile{Data: []byte(`{"name":"web"}`)},
	}

	got, err := project.LoadOrDiscover(store, fsys)
	if err != nil {
		t.Fatalf("LoadOrDiscover: %v", err)
	}

	if !reflect.DeepEqual(got, stored) {
		t.Errorf("LoadOrDiscover = %+v, want the stored list %+v", got, stored)
	}
	if store.didSave {
		t.Error("LoadOrDiscover saved on a cache hit")
	}
}

func TestLoadOrDiscoverScansAndSavesWhenNoManifest(t *testing.T) {
	store := &fakeStore{found: false}
	fsys := fstest.MapFS{
		"api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n")},
	}

	got, err := project.LoadOrDiscover(store, fsys)
	if err != nil {
		t.Fatalf("LoadOrDiscover: %v", err)
	}

	if len(got) != 1 || got[0].ManifestName != "example.com/api" {
		t.Fatalf("LoadOrDiscover = %+v, want the discovered api project", got)
	}
	if !store.didSave {
		t.Error("LoadOrDiscover did not save the discovered list")
	}
	if !reflect.DeepEqual(store.saved, got) {
		t.Errorf("saved %+v, want the returned list %+v", store.saved, got)
	}
}

func TestLoadOrDiscoverPropagatesDiscoveryErrorWithoutSaving(t *testing.T) {
	store := &fakeStore{found: false}
	fsys := fstest.MapFS{
		"web/package.json": &fstest.MapFile{Data: []byte("{ not valid json")},
	}

	if _, err := project.LoadOrDiscover(store, fsys); err == nil {
		t.Fatal("LoadOrDiscover did not return the discovery error")
	}
	if store.didSave {
		t.Error("LoadOrDiscover saved despite a discovery error")
	}
}
