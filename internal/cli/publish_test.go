package cli_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/publish"
)

// publishRecorder is a fake publish.Publisher that records each project it was
// asked to publish and can be told to fail. When resolved is set it reports that
// version, standing in for a build that derives a dynamic version.
type publishRecorder struct {
	published []string
	resolved  string
	err       error
}

func (r *publishRecorder) Publish(p project.Project, version string) (string, error) {
	r.published = append(r.published, p.Name+"@"+version)
	if r.resolved != "" {
		return r.resolved, r.err
	}
	return version, r.err
}

// npmOnly wires a single recorder as the npm publisher, for the Node-only tests.
func npmOnly(rec *publishRecorder) map[publish.Kind]publish.Publisher {
	return map[publish.Kind]publish.Publisher{publish.Npm: rec}
}

// publishers wires a recorder per ecosystem that publishes through a port.
func publishers(npm, pypi *publishRecorder) map[publish.Kind]publish.Publisher {
	return map[publish.Kind]publish.Publisher{
		publish.Npm:  npm,
		publish.Pypi: pypi,
	}
}

// publishMixedWorkspace pairs a configured Node, Go, and Python project, so a
// publish exercises the npm, published-by-tag, and not-yet-supported paths.
func publishMixedWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"web/package.json":   &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.0.0"}`)},
		"web/utilitas.yaml":  &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
		"api/go.mod":         &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml":  &fstest.MapFile{Data: []byte("version: 2.0.0\n")},
		"svc/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"svc\"\nversion = \"3.0.0\"\n")},
		"svc/utilitas.yaml":  &fstest.MapFile{Data: []byte("version: 3.0.0\n")},
	}
}

// publishDynamicWorkspace holds a Python project whose version is dynamic, with a
// version recorded in utilitas.yaml that publish must not treat as the manifest
// version.
func publishDynamicWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"svc/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"svc\"\ndynamic = [\"version\"]\n")},
		"svc/utilitas.yaml":  &fstest.MapFile{Data: []byte("version: 3.0.0\n")},
	}
}

// pypiOnly wires a single recorder as the pypi publisher.
func pypiOnly(rec *publishRecorder) map[publish.Kind]publish.Publisher {
	return map[publish.Kind]publish.Publisher{publish.Pypi: rec}
}

func TestPublishAppliedReportsResolvedDynamicVersion(t *testing.T) {
	rec := &publishRecorder{resolved: "7.7.7"}

	var out bytes.Buffer
	require.NoError(t, cli.RunPublish(nil, publishDynamicWorkspace(), pypiOnly(rec), &out, false, true))

	assert.Contains(t, out.String(), "published svc@7.7.7", "the applied output should report the version the build resolved")
	assert.Equal(t, []string{"svc@"}, rec.published, "the publisher is asked to publish with no manifest version")
}

func TestPublishPreviewMarksDynamicVersionResolvedAtBuild(t *testing.T) {
	rec := &publishRecorder{}

	var out bytes.Buffer
	require.NoError(t, cli.RunPublish(nil, publishDynamicWorkspace(), pypiOnly(rec), &out, false, false))

	text := out.String()
	assert.Contains(t, text, "resolved at build", "the preview should say a dynamic version is resolved at build")
	assert.NotContains(t, text, "svc@", "the preview must not print an empty version")
	assert.Empty(t, rec.published, "preview must not publish")
}

func TestPublishPreviewListsActionsWithoutPublishing(t *testing.T) {
	rec := &publishRecorder{}

	var out bytes.Buffer
	require.NoError(t, cli.RunPublish(nil, releaseNodeWorkspace(), npmOnly(rec), &out, false, false))

	assert.Contains(t, out.String(), "@org/web@1.0.0", "preview should describe the npm publish")
	assert.Empty(t, rec.published, "preview must not publish")
}

func TestPublishPreviewDescribesPyPIPublish(t *testing.T) {
	npmRec := &publishRecorder{}
	pypiRec := &publishRecorder{}

	var out bytes.Buffer
	require.NoError(t, cli.RunPublish(nil, publishMixedWorkspace(), publishers(npmRec, pypiRec), &out, false, false))

	assert.Contains(t, out.String(), "svc@3.0.0", "preview should describe the PyPI publish")
	assert.Contains(t, out.String(), "PyPI", "preview should name the PyPI registry")
	assert.Empty(t, pypiRec.published, "preview must not publish via pypi")
	assert.Empty(t, npmRec.published, "preview must not publish via npm")
}

func TestPublishWritePublishesNodeProject(t *testing.T) {
	rec := &publishRecorder{}

	var out bytes.Buffer
	require.NoError(t, cli.RunPublish(nil, releaseNodeWorkspace(), npmOnly(rec), &out, false, true))

	assert.Equal(t, []string{"@org/web@1.0.0"}, rec.published, "should publish the Node project")
	assert.Contains(t, out.String(), "published @org/web@1.0.0", "should report the publish")
}

func TestPublishWriteRoutesEachEcosystem(t *testing.T) {
	npmRec := &publishRecorder{}
	pypiRec := &publishRecorder{}

	var out bytes.Buffer
	require.NoError(t, cli.RunPublish(nil, publishMixedWorkspace(), publishers(npmRec, pypiRec), &out, false, true))

	assert.Equal(t, []string{"@org/web@1.0.0"}, npmRec.published, "the Node project should publish through the npm publisher")
	assert.Equal(t, []string{"svc@3.0.0"}, pypiRec.published, "the Python project should publish through the Pypi publisher")
	text := out.String()
	assert.Contains(t, text, "published svc@3.0.0", "should report the PyPI publish")
	assert.Contains(t, text, "example.com/api", "the Go project should be reported")
	assert.Contains(t, strings.ToLower(text), "tag", "the Go project should be reported as published via tag")
}

func TestPublishAbortsOnVersionMismatch(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.0.0"}`)},
		"web/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 9.9.9\n")},
	}
	rec := &publishRecorder{}

	var out bytes.Buffer
	err := cli.RunPublish(nil, fsys, npmOnly(rec), &out, false, true)
	require.Error(t, err, "a version mismatch must abort the publish")
	assert.Empty(t, rec.published, "nothing must be published on a mismatch")
}

func TestPublishNothingToPublish(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json": &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.0.0"}`)},
	}
	rec := &publishRecorder{}

	var out bytes.Buffer
	require.NoError(t, cli.RunPublish(nil, fsys, npmOnly(rec), &out, false, true))

	assert.Contains(t, out.String(), "nothing to publish", "should say nothing to publish")
	assert.Empty(t, rec.published, "must publish nothing")
}

func TestPublishDefaultsToConfiguredThenIncludesUnconfigured(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.0.0"}`)},
		"web/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
		"lib/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/lib","version":"2.0.0"}`)},
	}

	rec := &publishRecorder{}
	var out bytes.Buffer
	require.NoError(t, cli.RunPublish(nil, fsys, npmOnly(rec), &out, false, true))
	assert.Equal(t, []string{"@org/web@1.0.0"}, rec.published, "default run should publish only the configured project")

	recAll := &publishRecorder{}
	var outAll bytes.Buffer
	require.NoError(t, cli.RunPublish(nil, fsys, npmOnly(recAll), &outAll, true, true))
	assert.Len(t, recAll.published, 2, "--include-unconfigured should publish both projects")
}

func TestPublishSurfacesPublisherError(t *testing.T) {
	rec := &publishRecorder{err: errors.New("npm publish failed")}

	var out bytes.Buffer
	err := cli.RunPublish(nil, releaseNodeWorkspace(), npmOnly(rec), &out, false, true)
	require.Error(t, err, "a failed publish must be surfaced as an error")
}

func TestPublishLogsSummary(t *testing.T) {
	rec := &publishRecorder{}

	var logs, out bytes.Buffer
	require.NoError(t, cli.RunPublish(infoLogger(&logs), releaseNodeWorkspace(), npmOnly(rec), &out, false, true))

	assert.Contains(t, logs.String(), "published", "missing the publish summary log")
	assert.Contains(t, logs.String(), "npm=1", "summary should count the npm publish")
}

func TestPublishLogsPypiCount(t *testing.T) {
	npmRec := &publishRecorder{}
	pypiRec := &publishRecorder{}

	var logs, out bytes.Buffer
	require.NoError(t, cli.RunPublish(infoLogger(&logs), publishMixedWorkspace(), publishers(npmRec, pypiRec), &out, false, true))

	assert.Contains(t, logs.String(), "pypi=1", "summary log should count the pypi publish")
}
