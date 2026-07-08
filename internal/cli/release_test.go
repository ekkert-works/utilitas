package cli_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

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
	if err := cli.RunRelease(nil, releaseNodeWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	got, ok := rec.writes["web/package.json"]
	if !ok {
		t.Fatalf("web/package.json was not written; writes=%v", rec.writes)
	}
	if !strings.Contains(got, `"version": "1.1.0"`) {
		t.Errorf("package.json version not bumped to 1.1.0:\n%s", got)
	}
}

func TestReleaseWriteStagesNodePackageJSON(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, releaseNodeWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	want := []string{"web/utilitas.yaml", "web/package.json", "web/CHANGELOG.md"}
	if !slices.Equal(rec.commitFiles, want) {
		t.Errorf("staged files = %v, want the bumped package.json staged too %v", rec.commitFiles, want)
	}
}

func TestReleaseWriteStagesPythonPyproject(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: svc feature", Files: []string{"svc/main.py"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, releasePythonWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	want := []string{"svc/utilitas.yaml", "svc/pyproject.toml", "svc/CHANGELOG.md"}
	if !slices.Equal(rec.commitFiles, want) {
		t.Errorf("staged files = %v, want the bumped pyproject.toml staged too %v", rec.commitFiles, want)
	}
}

func TestReleasePreviewListsNodePackageJSON(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, releaseNodeWorkspace(), "main", commitsReturning(commits...), &out, false, false, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	if !strings.Contains(out.String(), "web/package.json") {
		t.Errorf("preview should list the package.json it would write\n%s", out.String())
	}
	if rec.touched() {
		t.Errorf("preview must change nothing, but effects ran: %v", rec.order)
	}
}

func TestReleasePreviewListsPythonPyproject(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: svc feature", Files: []string{"svc/main.py"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, releasePythonWorkspace(), "main", commitsReturning(commits...), &out, false, false, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	if !strings.Contains(out.String(), "svc/pyproject.toml") {
		t.Errorf("preview should list the pyproject.toml it would write\n%s", out.String())
	}
	if rec.touched() {
		t.Errorf("preview must change nothing, but effects ran: %v", rec.order)
	}
}

func TestReleaseWriteAppliesNextVersionToConfig(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	got, ok := rec.writes["api/utilitas.yaml"]
	if !ok {
		t.Fatalf("api/utilitas.yaml was not written; writes=%v", rec.writes)
	}
	if !strings.Contains(got, "version: 1.1.0") {
		t.Errorf("written utilitas.yaml missing the bumped version:\n%s", got)
	}
}

func TestReleaseWritePrependsChangelogSection(t *testing.T) {
	fsys := versionWorkspace()
	fsys["api/CHANGELOG.md"] = &fstest.MapFile{Data: []byte("# Changelog\n\n## 1.0.0\n\n### Features\n- first release\n")}
	commits := []version.Commit{{Subject: "feat: add health endpoint", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, fsys, "main", commitsReturning(commits...), &out, false, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	got, ok := rec.writes["api/CHANGELOG.md"]
	if !ok {
		t.Fatalf("api/CHANGELOG.md was not written; writes=%v", rec.writes)
	}
	if !strings.Contains(got, "## 1.1.0") || !strings.Contains(got, "- add health endpoint") {
		t.Errorf("changelog missing the new release:\n%s", got)
	}
	if strings.Index(got, "## 1.1.0") > strings.Index(got, "## 1.0.0") {
		t.Errorf("new release should sit above the old one:\n%s", got)
	}
	if strings.Count(got, "# Changelog") != 1 {
		t.Errorf("changelog should keep a single title:\n%s", got)
	}
}

func TestReleaseWriteCommitsExactlyTheWrittenFiles(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	if !rec.committed {
		t.Fatal("release --write must create a commit")
	}
	if !strings.HasPrefix(rec.commitMsg, "chore(release):") {
		t.Errorf("commit subject = %q, want a chore(release): prefix", rec.commitMsg)
	}
	want := []string{"api/utilitas.yaml", "api/CHANGELOG.md"}
	if !slices.Equal(rec.commitFiles, want) {
		t.Errorf("staged files = %v, want exactly the written files %v", rec.commitFiles, want)
	}
}

func TestReleaseWriteTagsEachReleasedProjectAfterTheCommit(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	want := []string{"example.com/api@1.1.0"}
	if !slices.Equal(rec.tags, want) {
		t.Errorf("created tags = %v, want %v", rec.tags, want)
	}
	commitAt := slices.Index(rec.order, "commit")
	tagAt := slices.Index(rec.order, "tag:example.com/api@1.1.0")
	if commitAt == -1 || tagAt == -1 || commitAt > tagAt {
		t.Errorf("tag must land after the commit, order = %v", rec.order)
	}
}

func TestReleaseCommitSubjectForSingleProject(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	if rec.commitMsg != "chore(release): example.com/api@1.1.0" {
		t.Errorf("commit message = %q, want the single release as the subject", rec.commitMsg)
	}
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
	if err := cli.RunRelease(nil, fsys, "main", commitsReturning(commits...), &out, false, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	subject := strings.SplitN(rec.commitMsg, "\n", 2)[0]
	if subject != "chore(release): release 2 projects" {
		t.Errorf("commit subject = %q, want a count summary", subject)
	}
	for _, want := range []string{"example.com/api@1.1.0", "example.com/db@2.1.0"} {
		if !strings.Contains(rec.commitMsg, want) {
			t.Errorf("commit body missing %q\n%s", want, rec.commitMsg)
		}
	}
}

func TestReleasePushPublishesAfterTagging(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, true, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	if !rec.pushed {
		t.Fatal("--push must publish the release")
	}
	if rec.order[len(rec.order)-1] != "push" {
		t.Errorf("push must run last, order = %v", rec.order)
	}
}

func TestReleasePushWithoutWriteIsAnError(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	err := cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, true, rec.effects())
	if err == nil {
		t.Fatal("release --push without --write must be an error")
	}
	if rec.touched() {
		t.Errorf("a rejected release must change nothing, but effects ran: %v", rec.order)
	}
}

func TestReleaseEmptyPlanReleasesNothing(t *testing.T) {
	commits := []version.Commit{{Subject: "docs: tidy the readme", Files: []string{"api/README.md"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	if !strings.Contains(out.String(), "nothing to release") {
		t.Errorf("empty plan should say nothing to release, got %q", out.String())
	}
	if rec.touched() {
		t.Errorf("empty plan must make no commit, but effects ran: %v", rec.order)
	}
}

func TestReleaseAbortsWhenTargetTagExists(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()
	rec.existing["example.com/api@1.1.0"] = true

	var out bytes.Buffer
	err := cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects())
	if err == nil {
		t.Fatal("an existing target tag must abort the release")
	}
	if rec.touched() {
		t.Errorf("a pre-flight abort must change nothing, but effects ran: %v", rec.order)
	}
}

func TestReleaseUnconfiguredProjectIsTaggedButNotVersionWritten(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, versionMixedWorkspace(), "main", commitsReturning(commits...), &out, true, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	if _, ok := rec.writes["web/utilitas.yaml"]; ok {
		t.Errorf("release must not create a utilitas.yaml for the unconfigured web; writes=%v", rec.writes)
	}
	if _, ok := rec.writes["web/CHANGELOG.md"]; !ok {
		t.Errorf("the released unconfigured web should still get a changelog; writes=%v", rec.writes)
	}
	if !slices.Contains(rec.tags, "@org/web@0.1.0") {
		t.Errorf("the released unconfigured web should still be tagged; tags=%v", rec.tags)
	}
}

func TestReleaseWriteReportsActionsToStdout(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	text := out.String()
	for _, want := range []string{"wrote api/utilitas.yaml", "wrote api/CHANGELOG.md", "committed chore(release): example.com/api@1.1.0", "created example.com/api@1.1.0"} {
		if !strings.Contains(text, want) {
			t.Errorf("apply output should report %q\n%s", want, text)
		}
	}
}

func TestReleaseLogsSummary(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var logs, out bytes.Buffer
	if err := cli.RunRelease(infoLogger(&logs), versionWorkspace(), "main", commitsReturning(commits...), &out, false, true, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	if !strings.Contains(logs.String(), "released") || !strings.Contains(logs.String(), "projects=1") {
		t.Errorf("missing the release summary log\n%s", logs.String())
	}
}

func TestReleasePreviewPrintsPlanAndChangesNothing(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, versionWorkspace(), "main", commitsReturning(commits...), &out, false, false, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	text := out.String()
	for _, want := range []string{"example.com/api", "1.0.0", "1.1.0", "minor"} {
		if !strings.Contains(text, want) {
			t.Errorf("preview output missing %q\n%s", want, text)
		}
	}
	if rec.touched() {
		t.Errorf("preview must change nothing, but effects ran: %v", rec.order)
	}
}

func TestReleasePreviewListsIntendedActions(t *testing.T) {
	fsys := versionWorkspace()
	fsys["api/CHANGELOG.md"] = &fstest.MapFile{Data: []byte("# Changelog\n")}
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	rec := newReleaseRecorder()

	var out bytes.Buffer
	if err := cli.RunRelease(nil, fsys, "main", commitsReturning(commits...), &out, false, false, false, rec.effects()); err != nil {
		t.Fatalf("RunRelease: %v", err)
	}

	text := out.String()
	for _, want := range []string{"api/utilitas.yaml", "api/CHANGELOG.md", "chore(release): example.com/api@1.1.0", "example.com/api@1.1.0"} {
		if !strings.Contains(text, want) {
			t.Errorf("preview should describe %q\n%s", want, text)
		}
	}
	if rec.touched() {
		t.Errorf("preview must change nothing, but effects ran: %v", rec.order)
	}
}
