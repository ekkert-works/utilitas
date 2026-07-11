package cli_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
)

// releaseRecorder captures every side effect RunRelease attempts, so a test can
// assert both what was written and the order the effects ran in.
type releaseRecorder struct {
	writes      map[string]string
	tags        []string
	existing    map[string]bool
	commitMsg   string
	commitFiles []string
	committed   bool
	pushed      bool
	order       []string
}

func newReleaseRecorder() *releaseRecorder {
	return &releaseRecorder{writes: map[string]string{}, existing: map[string]bool{}}
}

func (r *releaseRecorder) effects() usecases.ReleaseEffects {
	return usecases.ReleaseEffects{
		WriteFile: func(path, content string) error {
			r.writes[path] = content
			r.order = append(r.order, "write:"+path)
			return nil
		},
		TagExists: func(name string) (bool, error) {
			return r.existing[name], nil
		},
		CreateTag: func(name, _ string) error {
			r.tags = append(r.tags, name)
			r.order = append(r.order, "tag:"+name)
			return nil
		},
		Commit: func(message string, files []string) error {
			r.commitMsg = message
			r.commitFiles = files
			r.committed = true
			r.order = append(r.order, "commit")
			return nil
		},
		Push: func() error {
			r.pushed = true
			r.order = append(r.order, "push")
			return nil
		},
	}
}

func (r *releaseRecorder) touched() bool {
	return len(r.writes) > 0 || len(r.tags) > 0 || r.committed || r.pushed
}

// releaseNodeWorkspace is a single configured Node project whose package.json
// carries a version, so a release must keep it in sync with utilitas.yaml.
func releaseNodeWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"web/package.json": &fstest.MapFile{Data: []byte(`{
  "name": "@org/web",
  "version": "1.0.0"
}
`)},
		"web/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
	}
}

// releasePythonWorkspace is a single configured Python project whose pyproject.toml
// carries a version, so a release must keep it in sync with utilitas.yaml.
func releasePythonWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"svc/pyproject.toml": &fstest.MapFile{Data: []byte(`[project]
name = "svc"
version = "1.0.0"
`)},
		"svc/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
	}
}

func TestReleaseWriteBumpsNodePackageJSON(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, releaseNodeWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()))

	got, ok := rec.writes["web/package.json"]
	require.Truef(t, ok, "web/package.json was not written; writes=%v", rec.writes)
	assert.Contains(t, got, `"version": "1.1.0"`, "package.json version should be bumped to 1.1.0")
}

func TestReleaseWriteStagesNodePackageJSON(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, releaseNodeWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()))

	want := []string{"web/utilitas.yaml", "web/package.json", "web/CHANGELOG.md"}
	assert.Equal(t, want, rec.commitFiles, "the bumped package.json should be staged too")
}

func TestReleaseWriteStagesPythonPyproject(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: svc feature", Files: []string{"svc/main.py"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, releasePythonWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()))

	want := []string{"svc/utilitas.yaml", "svc/pyproject.toml", "svc/CHANGELOG.md"}
	assert.Equal(t, want, rec.commitFiles, "the bumped pyproject.toml should be staged too")
}

func TestReleasePreviewListsNodePackageJSON(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, releaseNodeWorkspace(), "main", commitsReturning(commits...), &out, false, false, false, rec.effects()))

	assert.Contains(t, out.String(), "web/package.json", "preview should list the package.json it would write")
	assert.Falsef(t, rec.touched(), "preview must change nothing, but effects ran: %v", rec.order)
}

func TestReleasePreviewListsPythonPyproject(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: svc feature", Files: []string{"svc/main.py"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, releasePythonWorkspace(), "main", commitsReturning(commits...), &out, false, false, false, rec.effects()))

	assert.Contains(t, out.String(), "svc/pyproject.toml", "preview should list the pyproject.toml it would write")
	assert.Falsef(t, rec.touched(), "preview must change nothing, but effects ran: %v", rec.order)
}

func TestReleaseWriteAppliesNextVersionToConfig(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()))

	got, ok := rec.writes["api/utilitas.yaml"]
	require.Truef(t, ok, "api/utilitas.yaml was not written; writes=%v", rec.writes)
	assert.Contains(t, got, "version: 1.1.0", "written utilitas.yaml should have the bumped version")
}

func TestReleaseWritePrependsChangelogSection(t *testing.T) {
	fsys := versionWorkspace()
	fsys["api/CHANGELOG.md"] = &fstest.MapFile{Data: []byte("# Changelog\n\n## 1.0.0\n\n### Features\n- first release\n")}
	commits := []version.Commit{{Subject: "feat: add health endpoint", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, fsys, "main", commitsReturning(commits...), &out, false, true, false, rec.effects()))

	got, ok := rec.writes["api/CHANGELOG.md"]
	require.Truef(t, ok, "api/CHANGELOG.md was not written; writes=%v", rec.writes)
	assert.Contains(t, got, "## 1.1.0", "changelog should list the new release")
	assert.Contains(t, got, "- add health endpoint", "changelog should list the new change")
	assert.Less(t, strings.Index(got, "## 1.1.0"), strings.Index(got, "## 1.0.0"), "new release should sit above the old one")
	assert.Equal(t, 1, strings.Count(got, "# Changelog"), "changelog should keep a single title")
}

func TestReleaseWriteCommitsExactlyTheWrittenFiles(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()))

	require.True(t, rec.committed, "release --write must create a commit")
	assert.Truef(t, strings.HasPrefix(rec.commitMsg, "chore(release):"), "commit subject %q should have a chore(release): prefix", rec.commitMsg)
	want := []string{"api/utilitas.yaml", "api/CHANGELOG.md"}
	assert.Equal(t, want, rec.commitFiles, "should stage exactly the written files")
}

func TestReleaseWriteTagsEachReleasedProjectAfterTheCommit(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()))

	want := []string{"example.com/api@1.1.0"}
	assert.Equal(t, want, rec.tags, "created tags")
	commitAt := slices.Index(rec.order, "commit")
	tagAt := slices.Index(rec.order, "tag:example.com/api@1.1.0")
	require.NotEqual(t, -1, commitAt, "a commit should have run")
	require.NotEqual(t, -1, tagAt, "a tag should have run")
	assert.Lessf(t, commitAt, tagAt, "tag must land after the commit, order = %v", rec.order)
}

func TestReleaseCommitSubjectForSingleProject(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()))

	assert.Equal(t, "chore(release): example.com/api@1.1.0", rec.commitMsg, "the single release should be the commit subject")
}

func TestReleaseCommitSubjectAndBodyForMultipleProjects(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
		"db/go.mod":         &fstest.MapFile{Data: []byte("module example.com/db\n")},
		"db/utilitas.yaml":  &fstest.MapFile{Data: []byte("version: 2.0.0\n")},
	}
	commits := []version.Commit{
		{Subject: "feat: api thing", Files: []string{"api/main.go"}},
		{Subject: "feat: db thing", Files: []string{"db/main.go"}},
	}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, fsys, "main", commitsReturning(commits...), &out, false, true, false, rec.effects()))

	subject := strings.SplitN(rec.commitMsg, "\n", 2)[0]
	assert.Equal(t, "chore(release): release 2 projects", subject, "commit subject should be a count summary")
	for _, want := range []string{"example.com/api@1.1.0", "example.com/db@2.1.0"} {
		assert.Containsf(t, rec.commitMsg, want, "commit body missing %q", want)
	}
}

func TestReleasePushPublishesAfterTagging(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, true, rec.effects()))

	require.True(t, rec.pushed, "--push must publish the release")
	assert.Equalf(t, "push", rec.order[len(rec.order)-1], "push must run last, order = %v", rec.order)
}

func TestReleasePushWithoutWriteIsAnError(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	err := cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, true, rec.effects())
	require.Error(t, err, "release --push without --write must be an error")
	assert.Falsef(t, rec.touched(), "a rejected release must change nothing, but effects ran: %v", rec.order)
}

func TestReleaseEmptyPlanReleasesNothing(t *testing.T) {
	commits := []version.Commit{{Subject: "docs: tidy the readme", Files: []string{"api/README.md"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()))

	assert.Contains(t, out.String(), "nothing to release", "empty plan should say nothing to release")
	assert.Falsef(t, rec.touched(), "empty plan must make no commit, but effects ran: %v", rec.order)
}

func TestReleaseAbortsWhenTargetTagExists(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()
	rec.existing["example.com/api@1.1.0"] = true

	var out bytes.Buffer
	err := cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects())
	require.Error(t, err, "an existing target tag must abort the release")
	assert.Falsef(t, rec.touched(), "a pre-flight abort must change nothing, but effects ran: %v", rec.order)
}

func TestReleaseUnconfiguredProjectIsTaggedButNotVersionWritten(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, versionMixedWorkspace(), "main", commitsReturning(commits...), &out, true, true, false, rec.effects()))

	assert.NotContains(t, rec.writes, "web/utilitas.yaml", "release must not create a utilitas.yaml for the unconfigured web")
	assert.Contains(t, rec.writes, "web/CHANGELOG.md", "the released unconfigured web should still get a changelog")
	assert.Contains(t, rec.tags, "@org/web@0.1.0", "the released unconfigured web should still be tagged")
}

func TestReleaseWriteReportsActionsToStdout(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()))

	text := out.String()
	for _, want := range []string{"wrote api/utilitas.yaml", "wrote api/CHANGELOG.md", "committed chore(release): example.com/api@1.1.0", "created example.com/api@1.1.0"} {
		assert.Containsf(t, text, want, "apply output should report %q", want)
	}
}

func TestReleaseLogsSummary(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var logs, out bytes.Buffer
	require.NoError(t, cli.RunRelease(infoLogger(&logs), versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()))

	assert.Contains(t, logs.String(), "released", "missing the release summary log")
	assert.Contains(t, logs.String(), "projects=1", "summary should count the released projects")
}

func TestReleasePreviewPrintsPlanAndChangesNothing(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, false, rec.effects()))

	text := out.String()
	for _, want := range []string{"example.com/api", "1.0.0", "1.1.0", "minor"} {
		assert.Containsf(t, text, want, "preview output missing %q", want)
	}
	assert.Falsef(t, rec.touched(), "preview must change nothing, but effects ran: %v", rec.order)
}

func TestReleasePreviewListsIntendedActions(t *testing.T) {
	fsys := versionWorkspace()
	fsys["api/CHANGELOG.md"] = &fstest.MapFile{Data: []byte("# Changelog\n")}
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	require.NoError(t, cli.RunRelease(nil, fsys, "main", commitsReturning(commits...), &out, false, false, false, rec.effects()))

	text := out.String()
	for _, want := range []string{"api/utilitas.yaml", "api/CHANGELOG.md", "chore(release): example.com/api@1.1.0", "example.com/api@1.1.0"} {
		assert.Containsf(t, text, want, "preview should describe %q", want)
	}
	assert.Falsef(t, rec.touched(), "preview must change nothing, but effects ran: %v", rec.order)
}
