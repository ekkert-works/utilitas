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
	err := cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/schema.sql"}, runner, newMemCache(), "lint", 4, 0, false, &out, false, true)
	if err != nil {
		t.Fatalf("RunRun returned %v; want nil when no project defines the task", err)
	}
	if runner.calls != 0 {
		t.Errorf("runner ran %d times; want 0 because no project defines a lint task\n%s", runner.calls, out.String())
	}
}

func TestRunSkipsAProjectWhoseTasksMapIsEmpty(t *testing.T) {
	runner := &okRunner{}
	fsys := fstest.MapFS{
		"web/package.json":  &fstest.MapFile{Data: []byte(`{"name":"@org/web"}`)},
		"web/utilitas.yaml": &fstest.MapFile{Data: []byte("tasks: {}\n")},
	}
	var out bytes.Buffer
	// "test" is a Node default, but an empty tasks map declares no tasks at all.
	err := cli.RunRun(context.Background(), nil, fsys, []string{"web/index.js"}, runner, newMemCache(), "test", 4, 0, false, &out, false, true)
	if err != nil {
		t.Fatalf("RunRun: %v", err)
	}
	if runner.calls != 0 {
		t.Errorf("runner ran %d times; want 0 for a project whose tasks map is empty\n%s", runner.calls, out.String())
	}
}

func TestRunJSONLabelsNoTaskSkipAsNotApplicable(t *testing.T) {
	var out bytes.Buffer
	// No project defines "lint", so each is a no-task skip, distinct from the
	// "skipped" used when a dependency failed.
	err := cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/schema.sql"}, &okRunner{}, newMemCache(), "lint", 4, 0, false, &out, true, true)
	if err != nil {
		t.Fatalf("RunRun: %v", err)
	}

	var got []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, out.String())
	}
	if len(got) != 3 {
		t.Fatalf("got %d entries, want 3", len(got))
	}
	for _, entry := range got {
		if entry.Status != "n/a" {
			t.Errorf("entry %q status = %q, want n/a", entry.Name, entry.Status)
		}
	}
}

func TestRunSummaryCountsNoTaskProjectsSeparately(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))

	err := cli.RunRun(context.Background(), logger, affectedWorkspace(), []string{"db/schema.sql"}, &okRunner{}, newMemCache(), "lint", 4, 0, false, io.Discard, false, true)
	if err != nil {
		t.Fatalf("RunRun: %v", err)
	}

	out := logs.String()
	if !strings.Contains(out, "notask=3") {
		t.Errorf("run summary should count 3 no-task projects\n%s", out)
	}
	if !strings.Contains(out, "ran=0") {
		t.Errorf("no-task projects should not be counted as ran\n%s", out)
	}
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
	err := cli.RunRun(context.Background(), nil, optInWorkspace(), []string{"a/main.go", "b/main.go"}, &okRunner{}, newMemCache(), "build", 4, 0, false, &out, false, false)
	if err != nil {
		t.Fatalf("RunRun: %v", err)
	}

	text := out.String()
	if !strings.Contains(text, "example.com/a") {
		t.Errorf("configured project a should be managed\n%s", text)
	}
	if strings.Contains(text, "example.com/b") {
		t.Errorf("unconfigured project b should not be managed by default\n%s", text)
	}
}

func TestRunAllIncludesUnconfiguredProjects(t *testing.T) {
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, optInWorkspace(), []string{"a/main.go", "b/main.go"}, &okRunner{}, newMemCache(), "build", 4, 0, false, &out, false, true)
	if err != nil {
		t.Fatalf("RunRun: %v", err)
	}

	text := out.String()
	for _, name := range []string{"example.com/a", "example.com/b"} {
		if !strings.Contains(text, name) {
			t.Errorf("--all should manage %q\n%s", name, text)
		}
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
	err := cli.RunRun(context.Background(), nil, globalDepRunWorkspace(), []string{"Dockerfile"}, runner, newMemCache(), "build", 4, 0, false, &out, false, false)
	if err != nil {
		t.Fatalf("RunRun: %v", err)
	}
	if runner.calls != 2 {
		t.Errorf("runner ran %d times; want 2 (every project on a global-dependency change)\n%s", runner.calls, out.String())
	}
}

func TestRunStreamsTaskOutputPrefixedWithProjectName(t *testing.T) {
	fsys := fstest.MapFS{
		"a/go.mod":  &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/main.go": &fstest.MapFile{Data: []byte("package main\n")},
	}
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, fsys, []string{"a/main.go"}, streamingRunner{}, newMemCache(), "build", 4, 0, false, &out, false, true)
	if err != nil {
		t.Fatalf("RunRun: %v", err)
	}
	if !strings.Contains(out.String(), "example.com/a | hello from task") {
		t.Errorf("want task output streamed live, prefixed with the project name\n%s", out.String())
	}
}

func TestRunReportsStatusForAffectedProjects(t *testing.T) {
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/schema.sql"}, &okRunner{}, newMemCache(), "build", 4, 0, false, &out, false, true)
	if err != nil {
		t.Fatalf("RunRun: %v", err)
	}

	text := out.String()
	for _, name := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		if !strings.Contains(text, name) {
			t.Errorf("summary missing %q\n%s", name, text)
		}
	}
	if !strings.Contains(text, "ok") {
		t.Errorf("summary missing ok status\n%s", text)
	}
}

func TestRunJSONReportsStatus(t *testing.T) {
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/schema.sql"}, &okRunner{}, newMemCache(), "build", 4, 0, false, &out, true, true)
	if err != nil {
		t.Fatalf("RunRun: %v", err)
	}

	var got []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, out.String())
	}
	if len(got) != 3 {
		t.Fatalf("got %d entries, want 3", len(got))
	}
	for _, entry := range got {
		if entry.Status != "ok" {
			t.Errorf("entry %q status = %q, want ok", entry.Name, entry.Status)
		}
	}
}

func TestRunFailsWhenATaskFails(t *testing.T) {
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/schema.sql"}, failingRunner{}, newMemCache(), "build", 4, 0, false, &out, false, true)
	if err == nil {
		t.Fatal("RunRun returned nil; want an error when a task fails")
	}
	if !strings.Contains(out.String(), "failed") {
		t.Errorf("summary should still report the failed task\n%s", out.String())
	}
}

func TestRunContinueRunsDependentsOfFailedDependency(t *testing.T) {
	// db <- api <- web; db's build fails. With continueOnFailure, api and web still
	// run, and the command still reports a failure because db failed.
	runner := &trackingRunner{failWorkdir: "db"}
	var out bytes.Buffer
	err := cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/go.mod"}, runner, newMemCache(), "build", 4, 0, true, &out, false, true)
	if err == nil {
		t.Fatalf("RunRun returned nil; want an error because db's task failed even under --continue\n%s", out.String())
	}

	runner.mu.Lock()
	defer runner.mu.Unlock()
	for _, workdir := range []string{"api", "web"} {
		if !runner.ran[workdir] {
			t.Errorf("%s should run under --continue despite its dependency db failing\n%s", workdir, out.String())
		}
	}
}

func TestRunDoesNotRepeatStreamedOutputForFailedTask(t *testing.T) {
	fsys := fstest.MapFS{
		"a/go.mod":  &fstest.MapFile{Data: []byte("module example.com/a\n")},
		"a/main.go": &fstest.MapFile{Data: []byte("package main\n")},
	}
	var out bytes.Buffer
	_ = cli.RunRun(context.Background(), nil, fsys, []string{"a/main.go"}, streamingFailingRunner{}, newMemCache(), "build", 4, 0, false, &out, false, true)

	// The output streams live once; it must not be re-printed in the summary.
	if got := strings.Count(out.String(), "boom"); got != 1 {
		t.Errorf("failed task output appears %d times, want 1 (streamed, not repeated)\n%s", got, out.String())
	}
}

func TestRunPrintsErrorWhenCommandCannotRun(t *testing.T) {
	var out bytes.Buffer
	_ = cli.RunRun(context.Background(), nil, affectedWorkspace(), []string{"db/schema.sql"}, erroringRunner{}, newMemCache(), "build", 4, 0, false, &out, false, true)
	if !strings.Contains(out.String(), "no such tool") {
		t.Errorf("summary should include the execution error\n%s", out.String())
	}
}

func TestRunLogsPerProjectAndSummary(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))

	err := cli.RunRun(context.Background(), logger, affectedWorkspace(), []string{"db/schema.sql"}, &okRunner{}, newMemCache(), "build", 4, 0, false, io.Discard, false, true)
	if err != nil {
		t.Fatalf("RunRun: %v", err)
	}

	out := logs.String()
	for _, name := range []string{"example.com/db", "example.com/api", "example.com/web"} {
		if !strings.Contains(out, name) {
			t.Errorf("logs missing a per-project event for %q\n%s", name, out)
		}
	}
	if !strings.Contains(out, "durationMs") {
		t.Errorf("logs missing the durationMs field\n%s", out)
	}
	if !strings.Contains(out, "run finished") || !strings.Contains(out, "total=3") {
		t.Errorf("logs missing the run summary\n%s", out)
	}
}

func TestRunLogsTaskStart(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))

	err := cli.RunRun(context.Background(), logger, affectedWorkspace(), []string{"db/schema.sql"}, &okRunner{}, newMemCache(), "build", 4, 0, false, io.Discard, false, true)
	if err != nil {
		t.Fatalf("RunRun: %v", err)
	}

	if !strings.Contains(logs.String(), "task started") {
		t.Errorf("logs missing a task started event\n%s", logs.String())
	}
}

func TestRunSummaryReportsCacheHitRate(t *testing.T) {
	cache := newMemCache()
	fsys := affectedWorkspace()
	changed := []string{"db/schema.sql"}
	runner := &okRunner{}

	// First run populates the cache for every affected project.
	if err := cli.RunRun(context.Background(), nil, fsys, changed, runner, cache, "build", 4, 0, false, io.Discard, false, true); err != nil {
		t.Fatalf("first run: %v", err)
	}

	// Second run replays them all, so the hit rate is 100%.
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := cli.RunRun(context.Background(), logger, fsys, changed, runner, cache, "build", 4, 0, false, io.Discard, false, true); err != nil {
		t.Fatalf("second run: %v", err)
	}

	if !strings.Contains(logs.String(), "cacheHitPct=100") {
		t.Errorf("summary missing cacheHitPct=100\n%s", logs.String())
	}
}

func TestRunReplaysFromCacheOnSecondRun(t *testing.T) {
	runner := &okRunner{}
	cache := newMemCache()
	fsys := affectedWorkspace()
	changed := []string{"db/schema.sql"}

	if err := cli.RunRun(context.Background(), nil, fsys, changed, runner, cache, "build", 4, 0, false, io.Discard, false, true); err != nil {
		t.Fatalf("first RunRun: %v", err)
	}
	afterFirst := runner.calls

	var out bytes.Buffer
	if err := cli.RunRun(context.Background(), nil, fsys, changed, runner, cache, "build", 4, 0, false, &out, false, true); err != nil {
		t.Fatalf("second RunRun: %v", err)
	}

	if runner.calls != afterFirst {
		t.Errorf("runner ran again on the second run: %d then %d", afterFirst, runner.calls)
	}
	if !strings.Contains(out.String(), "cached") {
		t.Errorf("second run should report cached\n%s", out.String())
	}
}
