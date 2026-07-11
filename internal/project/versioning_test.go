package project_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/project"
)

func TestReadVersioningModeReadsLockstep(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("name: root\nversioning: lockstep\n")},
	}

	got, err := project.ReadVersioningMode(fsys)
	require.NoError(t, err)
	assert.Equal(t, project.Lockstep, got)
}

func TestReadVersioningModeRejectsUnknownValue(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("name: root\nversioning: synchronised\n")},
	}

	_, err := project.ReadVersioningMode(fsys)
	require.Error(t, err, "an unknown versioning value should be a ConfigError")

	var configErr *project.ConfigError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "utilitas.yaml", configErr.Path)
	for _, want := range []string{"synchronised", "independent", "lockstep"} {
		assert.ErrorContainsf(t, err, want, "error should name %q", want)
	}
}

func TestVersioningInNonRootConfigIsRejected(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"services/api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\nversioning: lockstep\n")},
	}

	_, err := project.Discover(fsys)
	require.Error(t, err, "versioning outside the root should be a ConfigError")

	var configErr *project.ConfigError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "services/api/utilitas.yaml", configErr.Path)
	assert.ErrorContains(t, err, "versioning", "error should explain versioning is root-only")
	assert.ErrorContains(t, err, "root", "error should explain versioning is root-only")
}

func TestReadVersioningModeDefaultsToIndependent(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"no config file":         {},
		"config without the key": {"utilitas.yaml": &fstest.MapFile{Data: []byte("name: root\nversion: 1.0.0\n")}},
	}
	for name, fsys := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := project.ReadVersioningMode(fsys)
			require.NoError(t, err)
			assert.Equal(t, project.Independent, got)
		})
	}
}
