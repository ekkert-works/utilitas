package cli_test

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/project"
)

func TestRunDiscoverSavesManifestAndReportsCount(t *testing.T) {
	store := &stubStore{}
	fsys := fstest.MapFS{
		"api/go.mod":       &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"web/package.json": &fstest.MapFile{Data: []byte(`{"name":"web"}`)},
	}
	var out bytes.Buffer

	if err := cli.RunDiscover(nil, fsys, store, &out); err != nil {
		t.Fatalf("RunDiscover: %v", err)
	}

	if len(store.saved) != 2 {
		t.Fatalf("saved %d projects, want 2", len(store.saved))
	}
	if !strings.Contains(out.String(), "2") {
		t.Errorf("output %q does not report the discovered count", out.String())
	}
}

func TestRunDiscoverOverwritesStaleManifest(t *testing.T) {
	store := &stubStore{
		projects: []project.Project{{Name: "gone", Root: "gone"}},
		found:    true,
	}
	fsys := fstest.MapFS{
		"api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n")},
	}
	var out bytes.Buffer

	if err := cli.RunDiscover(nil, fsys, store, &out); err != nil {
		t.Fatalf("RunDiscover: %v", err)
	}

	if len(store.saved) != 1 || store.saved[0].ManifestName != "example.com/api" {
		t.Fatalf("saved %+v, want the freshly discovered api project", store.saved)
	}
}
