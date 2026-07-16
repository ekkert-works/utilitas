package publish_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/publish"
)

func TestPlanRoutesNodeToNpmWithManifestVersion(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json": &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.2.3"}`)},
	}
	projects := []project.Project{
		{Name: "@org/web", Language: project.Node, Root: "web"},
	}

	actions, err := publish.Plan(fsys, projects)
	require.NoError(t, err)
	require.Len(t, actions, 1)
	assert.Equal(t, publish.Npm, actions[0].Kind)
	assert.Equal(t, "1.2.3", actions[0].Version, "version should come from package.json")
}

func TestPlanRoutesGoToPublishedByTag(t *testing.T) {
	projects := []project.Project{
		{Name: "example.com/api", Language: project.Go, Root: "api"},
	}

	actions, err := publish.Plan(nil, projects)
	require.NoError(t, err)
	require.Len(t, actions, 1)
	assert.Equal(t, publish.GoTag, actions[0].Kind)
}

func TestPlanRoutesPythonToPypiWithManifestVersion(t *testing.T) {
	fsys := fstest.MapFS{
		"svc/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"svc\"\nversion = \"3.0.0\"\n")},
	}
	projects := []project.Project{
		{Name: "svc", Language: project.Python, Root: "svc"},
	}

	actions, err := publish.Plan(fsys, projects)
	require.NoError(t, err)
	require.Len(t, actions, 1)
	assert.Equal(t, publish.Pypi, actions[0].Kind)
	assert.Equal(t, "3.0.0", actions[0].Version, "version should come from pyproject.toml")
}

func TestPlanDynamicPythonSkipsParityAndManifestVersion(t *testing.T) {
	fsys := fstest.MapFS{
		"svc/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"svc\"\ndynamic = [\"version\"]\n")},
	}
	projects := []project.Project{
		{Name: "svc", Language: project.Python, Root: "svc", Version: "3.0.0", DynamicVersion: true},
	}

	actions, err := publish.Plan(fsys, projects)
	require.NoError(t, err, "a dynamic version has no manifest version to reconcile")
	require.Len(t, actions, 1)
	assert.Equal(t, publish.Pypi, actions[0].Kind)
	assert.Empty(t, actions[0].Version, "there is no manifest version until the build resolves it")
}

func TestPlanErrorsOnPythonVersionMismatch(t *testing.T) {
	fsys := fstest.MapFS{
		"svc/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"svc\"\nversion = \"3.0.0\"\n")},
	}
	projects := []project.Project{
		{Name: "svc", Language: project.Python, Root: "svc", Version: "9.9.9"},
	}

	_, err := publish.Plan(fsys, projects)
	require.Error(t, err, "disagreeing pyproject.toml and utilitas.yaml versions should error")
	assert.ErrorContains(t, err, "svc", "error should name the project")
}

func TestPlanErrorsOnVersionMismatch(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json": &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.2.3"}`)},
	}
	projects := []project.Project{
		{Name: "@org/web", Language: project.Node, Root: "web", Version: "9.9.9"},
	}

	_, err := publish.Plan(fsys, projects)
	require.Error(t, err, "disagreeing package.json and utilitas.yaml versions should error")
	assert.ErrorContains(t, err, "@org/web", "error should name the project")
}
