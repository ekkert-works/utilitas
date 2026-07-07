package cli_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/publish"
)

// publishRecorder is a fake publish.Publisher that records each project it was
// asked to publish and can be told to fail.
type publishRecorder struct {
	published []string
	err       error
}

func (r *publishRecorder) Publish(p project.Project, version string) error {
	r.published = append(r.published, p.Name+"@"+version)
	return r.err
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

func TestPublishPreviewListsActionsWithoutPublishing(t *testing.T) {
	rec := &publishRecorder{}

	var out bytes.Buffer
	if err := cli.RunPublish(nil, releaseNodeWorkspace(), npmOnly(rec), &out, false, false); err != nil {
		t.Fatalf("RunPublish: %v", err)
	}

	if !strings.Contains(out.String(), "@org/web@1.0.0") {
		t.Errorf("preview should describe the npm publish\n%s", out.String())
	}
	if len(rec.published) != 0 {
		t.Errorf("preview must not publish, but did: %v", rec.published)
	}
}

func TestPublishPreviewDescribesPyPIPublish(t *testing.T) {
	npmRec := &publishRecorder{}
	pypiRec := &publishRecorder{}

	var out bytes.Buffer
	if err := cli.RunPublish(nil, publishMixedWorkspace(), publishers(npmRec, pypiRec), &out, false, false); err != nil {
		t.Fatalf("RunPublish: %v", err)
	}

	if !strings.Contains(out.String(), "svc@3.0.0") || !strings.Contains(out.String(), "PyPI") {
		t.Errorf("preview should describe the PyPI publish\n%s", out.String())
	}
	if len(pypiRec.published) != 0 || len(npmRec.published) != 0 {
		t.Errorf("preview must not publish, but did: npm=%v pypi=%v", npmRec.published, pypiRec.published)
	}
}

func TestPublishWritePublishesNodeProject(t *testing.T) {
	rec := &publishRecorder{}

	var out bytes.Buffer
	if err := cli.RunPublish(nil, releaseNodeWorkspace(), npmOnly(rec), &out, false, true); err != nil {
		t.Fatalf("RunPublish: %v", err)
	}

	if len(rec.published) != 1 || rec.published[0] != "@org/web@1.0.0" {
		t.Errorf("published = %v, want [@org/web@1.0.0]", rec.published)
	}
	if !strings.Contains(out.String(), "published @org/web@1.0.0") {
		t.Errorf("should report the publish\n%s", out.String())
	}
}

func TestPublishWriteRoutesEachEcosystem(t *testing.T) {
	npmRec := &publishRecorder{}
	pypiRec := &publishRecorder{}

	var out bytes.Buffer
	if err := cli.RunPublish(nil, publishMixedWorkspace(), publishers(npmRec, pypiRec), &out, false, true); err != nil {
		t.Fatalf("RunPublish: %v", err)
	}

	if len(npmRec.published) != 1 || npmRec.published[0] != "@org/web@1.0.0" {
		t.Errorf("the Node project should publish through the npm publisher, got %v", npmRec.published)
	}
	if len(pypiRec.published) != 1 || pypiRec.published[0] != "svc@3.0.0" {
		t.Errorf("the Python project should publish through the Pypi publisher, got %v", pypiRec.published)
	}
	text := out.String()
	if !strings.Contains(text, "published svc@3.0.0") {
		t.Errorf("should report the PyPI publish\n%s", text)
	}
	if !strings.Contains(text, "example.com/api") || !strings.Contains(strings.ToLower(text), "tag") {
		t.Errorf("the Go project should be reported as published via tag\n%s", text)
	}
}

func TestPublishAbortsOnVersionMismatch(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.0.0"}`)},
		"web/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 9.9.9\n")},
	}
	rec := &publishRecorder{}

	var out bytes.Buffer
	err := cli.RunPublish(nil, fsys, npmOnly(rec), &out, false, true)
	if err == nil {
		t.Fatal("a version mismatch must abort the publish")
	}
	if len(rec.published) != 0 {
		t.Errorf("nothing must be published on a mismatch, but was: %v", rec.published)
	}
}

func TestPublishNothingToPublish(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json": &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.0.0"}`)},
	}
	rec := &publishRecorder{}

	var out bytes.Buffer
	if err := cli.RunPublish(nil, fsys, npmOnly(rec), &out, false, true); err != nil {
		t.Fatalf("RunPublish: %v", err)
	}

	if !strings.Contains(out.String(), "nothing to publish") {
		t.Errorf("should say nothing to publish\n%s", out.String())
	}
	if len(rec.published) != 0 {
		t.Errorf("must publish nothing: %v", rec.published)
	}
}

func TestPublishDefaultsToConfiguredThenIncludesUnconfigured(t *testing.T) {
	fsys := fstest.MapFS{
		"web/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/web","version":"1.0.0"}`)},
		"web/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
		"lib/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/lib","version":"2.0.0"}`)},
	}

	rec := &publishRecorder{}
	var out bytes.Buffer
	if err := cli.RunPublish(nil, fsys, npmOnly(rec), &out, false, true); err != nil {
		t.Fatalf("RunPublish: %v", err)
	}
	if len(rec.published) != 1 || rec.published[0] != "@org/web@1.0.0" {
		t.Errorf("default run should publish only the configured project, got %v", rec.published)
	}

	recAll := &publishRecorder{}
	var outAll bytes.Buffer
	if err := cli.RunPublish(nil, fsys, npmOnly(recAll), &outAll, true, true); err != nil {
		t.Fatalf("RunPublish --include-unconfigured: %v", err)
	}
	if len(recAll.published) != 2 {
		t.Errorf("--include-unconfigured should publish both projects, got %v", recAll.published)
	}
}

func TestPublishSurfacesPublisherError(t *testing.T) {
	rec := &publishRecorder{err: errors.New("npm publish failed")}

	var out bytes.Buffer
	err := cli.RunPublish(nil, releaseNodeWorkspace(), npmOnly(rec), &out, false, true)
	if err == nil {
		t.Fatal("a failed publish must be surfaced as an error")
	}
}

func TestPublishLogsSummary(t *testing.T) {
	rec := &publishRecorder{}

	var logs, out bytes.Buffer
	if err := cli.RunPublish(infoLogger(&logs), releaseNodeWorkspace(), npmOnly(rec), &out, false, true); err != nil {
		t.Fatalf("RunPublish: %v", err)
	}

	if !strings.Contains(logs.String(), "published") || !strings.Contains(logs.String(), "npm=1") {
		t.Errorf("missing the publish summary log\n%s", logs.String())
	}
}

func TestPublishLogsPypiCount(t *testing.T) {
	npmRec := &publishRecorder{}
	pypiRec := &publishRecorder{}

	var logs, out bytes.Buffer
	if err := cli.RunPublish(infoLogger(&logs), publishMixedWorkspace(), publishers(npmRec, pypiRec), &out, false, true); err != nil {
		t.Fatalf("RunPublish: %v", err)
	}

	if !strings.Contains(logs.String(), "pypi=1") {
		t.Errorf("summary log should count the pypi publish\n%s", logs.String())
	}
}
