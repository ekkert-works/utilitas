package manifest_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/adapters/manifest"
)

func TestLoadReportsNotFoundWhenNoManifest(t *testing.T) {
	store := manifest.New(t.TempDir())

	_, found := store.Load()

	if found {
		t.Fatal("Load reported found on an empty directory")
	}
}
