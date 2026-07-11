package usecases_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/usecases"
)

// TestAffectedReturnsProjectsAffectedByChangedFiles checks that a change under db
// in the db <- api <- web chain affects db and every project that transitively
// depends on it.
func TestAffectedReturnsProjectsAffectedByChangedFiles(t *testing.T) {
	names, err := usecases.Affected(affectedWorkspace(), []string{"db/schema.sql"}, true)
	require.NoError(t, err)

	for _, name := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		assert.Containsf(t, names, name, "affected should include %q", name)
	}
}
