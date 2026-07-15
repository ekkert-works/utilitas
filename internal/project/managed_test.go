package project_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/project"
)

func managedNames(projects []project.Project) []string {
	result := make([]string, len(projects))
	for i, p := range projects {
		result[i] = p.Name
	}
	return result
}

// TestManagedReturnsConfiguredThenAll checks that Managed discovers the workspace
// and keeps only the opted-in projects by default, and returns every discovered
// project when includeAll is set.
func TestManagedReturnsConfiguredThenAll(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
		"web/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/web"}`)},
	}

	configured, err := project.Managed(fsys, false)
	require.NoError(t, err)
	assert.Equal(t, []string{"api"}, managedNames(configured), "default should be the opted-in project only")

	all, err := project.Managed(fsys, true)
	require.NoError(t, err)
	assert.Len(t, all, 2, "includeAll should return every discovered project")
}
