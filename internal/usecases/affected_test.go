package usecases_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/usecases"
)

// TestAffectedReturnsProjectsAffectedByChangedFiles checks that a change under db
// in the db <- api <- web chain affects db and every project that transitively
// depends on it.
func TestAffectedReturnsProjectsAffectedByChangedFiles(t *testing.T) {
	names, err := usecases.Affected(affectedWorkspace(), []string{"db/schema.sql"}, true)
	if err != nil {
		t.Fatalf("Affected: %v", err)
	}

	got := map[string]bool{}
	for _, name := range names {
		got[name] = true
	}
	for _, name := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		if !got[name] {
			t.Errorf("affected = %v, want it to include %q", names, name)
		}
	}
}
