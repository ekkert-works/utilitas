package project_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/project"
)

func TestUnknownKeyInProjectConfigIsRejected(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module github.com/org/repo/services/api\n")},
		"services/api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\ntask:\n  build: go build\n")},
	}

	_, err := project.Discover(fsys)
	require.Error(t, err, "an unknown key should be a ConfigError")

	var configErr *project.ConfigError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "services/api/utilitas.yaml", configErr.Path)
	assert.ErrorContains(t, err, `unknown field "task"`, "error should name the unknown field")
}

func TestRootConfigCombinesProjectKeysAndGlobalDependencies(t *testing.T) {
	fsys := fstest.MapFS{
		"go.mod":        &fstest.MapFile{Data: []byte("module example.com/root\n")},
		"utilitas.yaml": &fstest.MapFile{Data: []byte("name: root\nglobal_dependencies:\n  - Dockerfile\n")},
	}

	projects, err := project.Discover(fsys)
	require.NoError(t, err, "the root project with global_dependencies should parse")
	require.Len(t, projects, 1)
	assert.Equal(t, "root", projects[0].Name, "a single project named root")
}

func TestGlobalDependenciesInNonRootConfigIsRejected(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"services/api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\nglobal_dependencies:\n  - Dockerfile\n")},
	}

	_, err := project.Discover(fsys)
	require.Error(t, err, "global_dependencies outside the root should be a ConfigError")

	var configErr *project.ConfigError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "services/api/utilitas.yaml", configErr.Path)
	assert.ErrorContains(t, err, "global_dependencies", "error should explain global_dependencies is root-only")
	assert.ErrorContains(t, err, "root", "error should explain global_dependencies is root-only")
}

func TestCacheInNonRootConfigIsRejected(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"services/api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\ncache:\n  max_size: 1GiB\n")},
	}

	_, err := project.Discover(fsys)
	require.Error(t, err, "cache outside the root should be a ConfigError")

	var configErr *project.ConfigError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "services/api/utilitas.yaml", configErr.Path)
	assert.ErrorContains(t, err, "cache", "error should explain cache is root-only")
	assert.ErrorContains(t, err, "root", "error should explain cache is root-only")
}

func TestBlankDependsOnEntryIsRejected(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"services/api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\ndepends_on:\n  - \"\"\n")},
	}

	_, err := project.Discover(fsys)
	require.Error(t, err, "a blank depends_on entry should be a ConfigError")

	var configErr *project.ConfigError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "services/api/utilitas.yaml", configErr.Path)
	assert.ErrorContains(t, err, "depends_on", "error should mention depends_on")
}
