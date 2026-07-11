package project_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/project"
)

func TestReadGlobalDependenciesReturnsTheConfiguredGlobs(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("global_dependencies:\n  - Dockerfile\n  - .github/workflows/**\n")},
	}

	got, err := project.ReadGlobalDependencies(fsys)
	require.NoError(t, err)

	want := []string{"Dockerfile", ".github/workflows/**"}
	assert.Equal(t, want, got)
}

func TestReadGlobalDependenciesReturnsGlobsAlongsideProjectKeys(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("name: root\nversion: 1.0.0\nglobal_dependencies:\n  - Dockerfile\n")},
	}

	got, err := project.ReadGlobalDependencies(fsys)
	require.NoError(t, err)

	want := []string{"Dockerfile"}
	assert.Equal(t, want, got)
}

func TestReadGlobalDependenciesRejectsUnknownKey(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("global_dependencies:\n  - Dockerfile\nglobl_deps:\n  - x\n")},
	}

	_, err := project.ReadGlobalDependencies(fsys)
	require.Error(t, err, "an unknown key should be a ConfigError")

	var configErr *project.ConfigError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "utilitas.yaml", configErr.Path)
	assert.ErrorContains(t, err, `unknown field "globl_deps"`, "error should name the unknown field")
}

func TestReadGlobalDependenciesReturnsNilWhenUnconfigured(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"no config file":         {},
		"config without the key": {"utilitas.yaml": &fstest.MapFile{Data: []byte("name: example\nversion: 1.0.0\n")}},
	}
	for name, fsys := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := project.ReadGlobalDependencies(fsys)
			require.NoError(t, err)
			assert.Nil(t, got, "should be nil when unconfigured")
		})
	}
}
