package usecases_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/usecases"
)

// mixedWorkspace pairs a project that opts in with a utilitas.yaml with one
// discovered from its manifest alone.
func mixedWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
		"web/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/web"}`)},
	}
}

func names(projects []project.Project) []string {
	result := make([]string, len(projects))
	for i, p := range projects {
		result[i] = p.Name
	}
	return result
}

// TestListProjectsReturnsConfiguredThenAll checks that ListProjects returns only
// the opted-in projects by default and every discovered project when includeAll
// is set.
func TestListProjectsReturnsConfiguredThenAll(t *testing.T) {
	configured, err := usecases.ListProjects(mixedWorkspace(), false)
	require.NoError(t, err)
	assert.Equal(t, []string{"api"}, names(configured), "default should be the opted-in project only")

	all, err := usecases.ListProjects(mixedWorkspace(), true)
	require.NoError(t, err)
	assert.Len(t, names(all), 2, "includeAll should return every discovered project")
}
