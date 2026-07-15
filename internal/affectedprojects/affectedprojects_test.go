package affectedprojects_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/affectedprojects"
)

// affectedWorkspace is the db <- api <- web chain: api requires db and web
// requires api.
func affectedWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"db/go.mod":  &fstest.MapFile{Data: []byte("module example.com/db\n")},
		"api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n\nrequire example.com/db v0.0.0\n")},
		"web/go.mod": &fstest.MapFile{Data: []byte("module example.com/web\n\nrequire example.com/api v0.0.0\n")},
	}
}

// TestAffectedReturnsProjectsAffectedByChangedFiles checks that a change under db
// in the db <- api <- web chain affects db and every project that transitively
// depends on it.
func TestAffectedReturnsProjectsAffectedByChangedFiles(t *testing.T) {
	names, err := affectedprojects.Affected(affectedWorkspace(), []string{"db/schema.sql"}, true)
	require.NoError(t, err)

	for _, name := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		assert.Containsf(t, names, name, "affected should include %q", name)
	}
}
