package planpublish_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/planpublish"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/publish"
)

// fakePublisher reports a fixed resolved version, whatever version it is asked to
// publish, so a test can prove ApplyPublish surfaces what the publisher reported.
type fakePublisher struct{ resolved string }

func (f fakePublisher) Publish(project.Project, string) (string, error) {
	return f.resolved, nil
}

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

// TestApplyPublishReportsResolvedVersion checks that ApplyPublish returns each
// published action carrying the version the publisher reported, so a dynamic
// version resolved at build time reaches the caller.
func TestApplyPublishReportsResolvedVersion(t *testing.T) {
	actions := []publish.Action{
		{Project: project.Project{Name: "svc"}, Kind: publish.Pypi},
	}
	publishers := map[publish.Kind]publish.Publisher{
		publish.Pypi: fakePublisher{resolved: "2.5.0"},
	}

	applied, counts, err := planpublish.ApplyPublish(publishers, actions)
	require.NoError(t, err)
	require.Len(t, applied, 1)
	assert.Equal(t, "2.5.0", applied[0].Version, "the resolved version should be surfaced")
	assert.Equal(t, 1, counts[publish.Pypi], "the pypi publish should be counted")
}
