package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/task"
)

type okRunner struct {
	mu    sync.Mutex
	calls int
}

func (r *okRunner) Run(_ context.Context, _, _ string) (task.Result, error) {
	r.mu.Lock()
	r.calls++
	r.mu.Unlock()
	return task.Result{ExitCode: 0, Output: "ok"}, nil
}

type failingRunner struct{}

func (failingRunner) Run(_ context.Context, _, _ string) (task.Result, error) {
	return task.Result{ExitCode: 1, Output: "boom"}, nil
}

type streamingRunner struct{}

func (streamingRunner) Run(_ context.Context, _, _ string) (task.Result, error) {
	return task.Result{ExitCode: 0, Output: "hello from task\n"}, nil
}

func (streamingRunner) RunStreamed(_ context.Context, _, _ string, out io.Writer) (task.Result, error) {
	io.WriteString(out, "hello from task\n")
	return task.Result{ExitCode: 0, Output: "hello from task\n"}, nil
}

type streamingFailingRunner struct{}

func (streamingFailingRunner) Run(_ context.Context, _, _ string) (task.Result, error) {
	return task.Result{ExitCode: 1, Output: "boom\n"}, nil
}

func (streamingFailingRunner) RunStreamed(_ context.Context, _, _ string, out io.Writer) (task.Result, error) {
	io.WriteString(out, "boom\n")
	return task.Result{ExitCode: 1, Output: "boom\n"}, nil
}

type erroringRunner struct{}

func (erroringRunner) Run(_ context.Context, _, _ string) (task.Result, error) {
	return task.Result{}, errors.New("no such tool")
}

// trackingRunner records which project directories ran and fails the one at
// failWorkdir, so a test can assert that a dependent still ran under --continue.
type trackingRunner struct {
	mu          sync.Mutex
	failWorkdir string
	ran         map[string]bool
}

func (r *trackingRunner) Run(_ context.Context, workdir, _ string) (task.Result, error) {
	r.mu.Lock()
	if r.ran == nil {
		r.ran = map[string]bool{}
	}
	r.ran[workdir] = true
	r.mu.Unlock()

	if workdir == r.failWorkdir {
		return task.Result{ExitCode: 1, Output: "boom"}, nil
	}
	return task.Result{ExitCode: 0}, nil
}

type memCache struct {
	mu sync.Mutex
	m  map[string]task.Result
}

func newMemCache() *memCache {
	return &memCache{m: map[string]task.Result{}}
}

func (c *memCache) Get(key string) (task.Result, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, ok := c.m[key]
	return r, ok
}

func (c *memCache) Put(key string, result task.Result) error {
	c.mu.Lock()
	c.m[key] = result
	c.mu.Unlock()
	return nil
}

func TestRunSkipsProjectsThatDoNotDefineTheTask(t *testing.T) {
	runner := &okRunner{}
	var out bytes.Buffer
	// No project in the workspace defines a "lint" task.
	err := cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/schema.sql"}, runner, newMemCache(), "lint", 4, 0, false, &out, false, true, false)
	require.NoError(t, err, "want nil when no project defines the task")
	assert.Zerof(t, runner.calls, "runner ran but no project defines a lint task\n%s", out.String())
}

func TestRunSkipsAProjectWhoseTasksMapIsEmpty(t *testing.T) {
	runner := &okRunner{}
	fsys := fstest.MapFS{
		"web/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/web"}`)},
		"web/utilitas.yaml": &fstest.MapFile{Data: []byte("tasks: {}\n")},
	}
	var out bytes.Buffer
	// "test" is a Node default, but an empty tasks map declares no tasks at all.
	err := cli.RunRun(context.Background(), nil, fsys, []string{"web/index.js"}, runner, newMemCache(), "test", 4, 0, false, &out, false, true, false)
	require.NoError(t, err)
	assert.Zerof(t, runner.calls, "runner ran but the tasks map is empty\n%s", out.String())
}

func TestRunJSONLabelsNoTaskSkipAsNotApplicable(t *testing.T) {
	var out bytes.Buffer
	// No project defines "lint", so each is a no-task skip, distinct from the
	// "skipped" used when a dependency failed.
	err := cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/schema.sql"}, &okRunner{}, newMemCache(), "lint", 4, 0, false, &out, true, true, false)
	require.NoError(t, err)

	var got []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	}
	require.NoErrorf(t, json.Unmarshal(out.Bytes(), &got), "output is not valid JSON\n%s", out.String())
	require.Len(t, got, 3)
	for _, entry := range got {
		assert.Equalf(t, "n/a", entry.Status, "entry %q status", entry.Name)
	}
}

func TestRunSummaryCountsNoTaskProjectsSeparately(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))

	err := cli.RunRun(context.Background(), logger, affectedWorkspace(), []string{"db/schema.sql"}, &okRunner{}, newMemCache(), "lint", 4, 0, false, io.Discard, false, true, false)
	require.NoError(t, err)

	out := logs.String()
	assert.Contains(t, out, "notask=3", "run summary should count 3 no-task projects")
	assert.Contains(t, out, "ran=0", "no-task projects should not be counted as ran")
}

func optInWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"a/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/main.go":       &fstest.MapFile{Data: []byte("package main\n")},
		"a/utilitas.yaml": &fstest.MapFile{Data: []byte("tasks:\n  build: echo a\n")},
		"b/go.mod":        &fstest.MapFile{Data: []byte("module example.com/b\n")},
		"b/main.go":       &fstest.MapFile{Data: []byte("package main\n")},
	}
}

func TestRunDefaultsToConfiguredProjectsOnly(t *testing.T) {
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, optInWorkspace(), []string{"a/main.go", "b/main.go"}, &okRunner{}, newMemCache(), "build", 4, 0, false, &out, false, false, false)
	require.NoError(t, err)

	text := out.String()
	assert.Contains(t, text, "example.com/a", "configured project a should be managed")
	assert.NotContains(t, text, "example.com/b", "unconfigured project b should not be managed by default")
}

func TestRunAllIncludesUnconfiguredProjects(t *testing.T) {
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, optInWorkspace(), []string{"a/main.go", "b/main.go"}, &okRunner{}, newMemCache(), "build", 4, 0, false, &out, false, true, false)
	require.NoError(t, err)

	text := out.String()
	for _, name := range []string{"example.com/a", "example.com/b"} {
		assert.Containsf(t, text, name, "--all should manage %q", name)
	}
}

// globalDepRunWorkspace declares a root global_dependencies glob over two
// independent projects that each define a build task.
func globalDepRunWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"utilitas.yaml":   &fstest.MapFile{Data: []byte("global_dependencies:\n  - Dockerfile\n")},
		"a/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/main.go":       &fstest.MapFile{Data: []byte("package main\n")},
		"a/utilitas.yaml": &fstest.MapFile{Data: []byte("tasks:\n  build: echo a\n")},
		"b/go.mod":        &fstest.MapFile{Data: []byte("module example.com/b\n")},
		"b/main.go":       &fstest.MapFile{Data: []byte("package main\n")},
		"b/utilitas.yaml": &fstest.MapFile{Data: []byte("tasks:\n  build: echo b\n")},
	}
}

func TestRunRunsEveryProjectOnGlobalDependencyChange(t *testing.T) {
	runner := &okRunner{}
	var out bytes.Buffer
	// The Dockerfile belongs to no project, but it is a declared global dependency.
	err := cli.RunRun(context.Background(), nil, globalDepRunWorkspace(), []string{"Dockerfile"}, runner, newMemCache(), "build", 4, 0, false, &out, false, false, false)
	require.NoError(t, err)
	assert.Equalf(t, 2, runner.calls, "every project should run on a global-dependency change\n%s", out.String())
}

// twoConfiguredWorkspace has two independent projects, each opted in with a
// build task, so an unscoped run manages both.
func twoConfiguredWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"a/go.mod":        &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/main.go":       &fstest.MapFile{Data: []byte("package main\n")},
		"a/utilitas.yaml": &fstest.MapFile{Data: []byte("tasks:\n  build: echo a\n")},
		"b/go.mod":        &fstest.MapFile{Data: []byte("module example.com/b\n")},
		"b/main.go":       &fstest.MapFile{Data: []byte("package main\n")},
		"b/utilitas.yaml": &fstest.MapFile{Data: []byte("tasks:\n  build: echo b\n")},
	}
}

func TestRunAllProjectsRunsEveryManagedProjectWithoutAChangeSet(t *testing.T) {
	runner := &okRunner{}
	var out bytes.Buffer
	// An unscoped run (allProjects) with no change set runs every managed project.
	err := cli.RunRun(context.Background(), nil, twoConfiguredWorkspace(), nil, runner, newMemCache(), "build", 4, 0, false, &out, false, false, true)
	require.NoError(t, err)

	assert.Equalf(t, 2, runner.calls, "every managed project should run when unscoped\n%s", out.String())
	for _, name := range []string{"example.com/a", "example.com/b"} {
		assert.Containsf(t, out.String(), name, "summary missing %q", name)
	}
}

func TestRunScopedRunsNothingWhenTheChangeSetTouchesNoProject(t *testing.T) {
	runner := &okRunner{}
	var out bytes.Buffer
	// A scoped run (allProjects=false) whose change set maps to no project runs
	// nothing, unlike an unscoped run over the same workspace.
	err := cli.RunRun(context.Background(), nil, twoConfiguredWorkspace(), []string{"README.md"}, runner, newMemCache(), "build", 4, 0, false, &out, false, false, false)
	require.NoError(t, err)

	assert.Zerof(t, runner.calls, "a scoped run should skip projects the change set does not affect\n%s", out.String())
}

func TestRunPrintsANoteWhenThereAreNoProjectsToRun(t *testing.T) {
	var out bytes.Buffer
	// A scoped run whose change set maps to no project has an empty result set.
	err := cli.RunRun(context.Background(), nil, twoConfiguredWorkspace(), []string{"README.md"}, &okRunner{}, newMemCache(), "build", 4, 0, false, &out, false, false, false)
	require.NoError(t, err)

	assert.Contains(t, out.String(), "No projects to run", "an empty run should say so, not print a bare header")
}

func TestRunAllProjectsReplaysFromCacheWhenNothingChanged(t *testing.T) {
	runner := &okRunner{}
	cache := newMemCache()
	fsys := twoConfiguredWorkspace()

	// First unscoped run populates the cache for every project.
	require.NoError(t, cli.RunRun(context.Background(), nil, fsys, nil, runner, cache, "build", 4, 0, false, io.Discard, false, false, true), "first run")
	afterFirst := runner.calls

	// A second unscoped run with unchanged content replays every project.
	var out bytes.Buffer
	require.NoError(t, cli.RunRun(context.Background(), nil, fsys, nil, runner, cache, "build", 4, 0, false, &out, false, false, true), "second run")

	assert.Equal(t, afterFirst, runner.calls, "unchanged projects should replay from the cache, not run again")
	assert.Contains(t, out.String(), "cached", "a second unscoped run over unchanged content should be served from the cache")
}

func TestRunStreamsTaskOutputPrefixedWithProjectName(t *testing.T) {
	fsys := fstest.MapFS{
		"a/go.mod":  &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/main.go": &fstest.MapFile{Data: []byte("package main\n")},
	}
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, fsys, []string{"a/main.go"}, streamingRunner{}, newMemCache(), "build", 4, 0, false, &out, false, true, false)
	require.NoError(t, err)
	assert.Contains(t, out.String(), "example.com/a | hello from task", "task output should be streamed live, prefixed with the project name")
}

func TestRunReplaysCachedOutputPrefixedOnASecondRun(t *testing.T) {
	fsys := fstest.MapFS{
		"a/go.mod":  &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/main.go": &fstest.MapFile{Data: []byte("package main\n")},
	}
	cache := newMemCache()

	var first bytes.Buffer
	require.NoError(t, cli.RunRun(context.Background(), nil, fsys, []string{"a/main.go"}, streamingRunner{}, cache, "build", 4, 0, false, &first, false, true, false))

	var second bytes.Buffer
	require.NoError(t, cli.RunRun(context.Background(), nil, fsys, []string{"a/main.go"}, streamingRunner{}, cache, "build", 4, 0, false, &second, false, true, false))

	require.Contains(t, second.String(), "cached", "the second run should be served from the cache")
	assert.Contains(t, second.String(), "example.com/a | hello from task", "cached output should be replayed, prefixed with the project name, on a cache hit")
}

func TestRunReportsStatusForAffectedProjects(t *testing.T) {
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/schema.sql"}, &okRunner{}, newMemCache(), "build", 4, 0, false, &out, false, true, false)
	require.NoError(t, err)

	text := out.String()
	for _, name := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		assert.Containsf(t, text, name, "summary missing %q", name)
	}
	assert.Contains(t, text, "ok", "summary missing ok status")
}

func TestRunJSONReportsStatus(t *testing.T) {
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/schema.sql"}, &okRunner{}, newMemCache(), "build", 4, 0, false, &out, true, true, false)
	require.NoError(t, err)

	var got []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	}
	require.NoErrorf(t, json.Unmarshal(out.Bytes(), &got), "output is not valid JSON\n%s", out.String())
	require.Len(t, got, 3)
	for _, entry := range got {
		assert.Equalf(t, "ok", entry.Status, "entry %q status", entry.Name)
	}
}

func TestRunFailsWhenATaskFails(t *testing.T) {
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/schema.sql"}, failingRunner{}, newMemCache(), "build", 4, 0, false, &out, false, true, false)
	require.Error(t, err, "want an error when a task fails")
	assert.Contains(t, out.String(), "failed", "summary should still report the failed task")
}

func TestRunContinueRunsDependentsOfFailedDependency(t *testing.T) {
	// db <- api <- web; db's build fails. With continueOnFailure, api and web still
	// run, and the command still reports a failure because db failed.
	runner := &trackingRunner{failWorkdir: "db"}
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/go.mod"}, runner, newMemCache(), "build", 4, 0, true, &out, false, true, false)
	require.Errorf(t, err, "want an error because db's task failed even under --continue\n%s", out.String())

	runner.mu.Lock()
	defer runner.mu.Unlock()
	for _, workdir := range []string{"api", "web"} {
		assert.Truef(t, runner.ran[workdir], "%s should run under --continue despite its dependency db failing", workdir)
	}
}

func TestRunDoesNotRepeatStreamedOutputForFailedTask(t *testing.T) {
	fsys := fstest.MapFS{
		"a/go.mod":  &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/main.go": &fstest.MapFile{Data: []byte("package main\n")},
	}
	var out bytes.Buffer
	_ = cli.RunRun(context.Background(), nil, fsys, []string{"a/main.go"}, streamingFailingRunner{}, newMemCache(), "build", 4, 0, false, &out, false, true, false)

	// The output streams live once; it must not be re-printed in the summary.
	assert.Equalf(t, 1, strings.Count(out.String(), "boom"), "failed task output should stream once, not be repeated\n%s", out.String())
}

func TestRunPrintsErrorWhenCommandCannotRun(t *testing.T) {
	var out bytes.Buffer
	_ = cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/schema.sql"}, erroringRunner{}, newMemCache(), "build", 4, 0, false, &out, false, true, false)
	assert.Contains(t, out.String(), "no such tool", "summary should include the execution error")
}

func TestRunLogsPerProjectAndSummary(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))

	err := cli.RunRun(context.Background(), logger, affectedWorkspace(), []string{"db/schema.sql"}, &okRunner{}, newMemCache(), "build", 4, 0, false, io.Discard, false, true, false)
	require.NoError(t, err)

	out := logs.String()
	for _, name := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		assert.Containsf(t, out, name, "logs missing a per-project event for %q", name)
	}
	assert.Contains(t, out, "durationMs", "logs missing the durationMs field")
	assert.Contains(t, out, "run finished", "logs missing the run summary")
	assert.Contains(t, out, "total=3", "run summary should count every project")
}

func TestRunLogsTaskStart(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))

	err := cli.RunRun(context.Background(), logger, affectedWorkspace(), []string{"db/schema.sql"}, &okRunner{}, newMemCache(), "build", 4, 0, false, io.Discard, false, true, false)
	require.NoError(t, err)

	assert.Contains(t, logs.String(), "task started", "logs missing a task started event")
}

func TestRunSummaryReportsCacheHitRate(t *testing.T) {
	cache := newMemCache()
	fsys := affectedWorkspace()
	changed := []string{"db/schema.sql"}
	runner := &okRunner{}

	// First run populates the cache for every affected project.
	require.NoError(t, cli.RunRun(context.Background(), nil, fsys, changed, runner, cache, "build", 4, 0, false, io.Discard, false, true, false), "first run")

	// Second run replays them all, so the hit rate is 100%.
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))
	require.NoError(t, cli.RunRun(context.Background(), logger, fsys, changed, runner, cache, "build", 4, 0, false, io.Discard, false, true, false), "second run")

	assert.Contains(t, logs.String(), "cacheHitPct=100", "summary should report a 100% cache hit rate")
}

func TestRunReplaysFromCacheOnSecondRun(t *testing.T) {
	runner := &okRunner{}
	cache := newMemCache()
	fsys := affectedWorkspace()
	changed := []string{"db/schema.sql"}

	require.NoError(t, cli.RunRun(context.Background(), nil, fsys, changed, runner, cache, "build", 4, 0, false, io.Discard, false, true, false), "first RunRun")
	afterFirst := runner.calls

	var out bytes.Buffer
	require.NoError(t, cli.RunRun(context.Background(), nil, fsys, changed, runner, cache, "build", 4, 0, false, &out, false, true, false), "second RunRun")

	assert.Equal(t, afterFirst, runner.calls, "runner should not run again on the second run")
	assert.Contains(t, out.String(), "cached", "second run should report cached")
}
