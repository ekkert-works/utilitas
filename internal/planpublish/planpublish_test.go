package planpublish_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/planpublish"
	"github.com/ekkert/utilitas/internal/publish"
)

// TestPublishSelectsReleasedProjectsPerRegistry checks that PlanPublish routes a
// Node project to npm and a Python project to PyPI.
func TestPublishSelectsReleasedProjectsPerRegistry(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json":   &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.0.0"}`)},
		"web/utilitas.yaml":  &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
		"svc/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"svc\"\nversion = \"3.0.0\"\n")},
		"svc/utilitas.yaml":  &fstest.MapFile{Data: []byte("version: 3.0.0\n")},
	}

	actions, err := planpublish.PlanPublish(fsys, false)
	require.NoError(t, err)

	kinds := map[string]publish.Kind{}
	for _, a := range actions {
		kinds[a.Project.Name] = a.Kind
	}
	assert.Equal(t, publish.Npm, kinds["@org/web"], "web kind")
	assert.Equal(t, publish.Pypi, kinds["svc"], "svc kind")
}
