package task

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// CacheStore stores and retrieves task results by cache key. It is an outbound
// port; an adapter provides the storage.
type CacheStore interface {
	Get(key string) (Result, bool)
	Put(key string, result Result) error
}

// ProjectResult is the outcome of running a task for one project.
type ProjectResult struct {
	Project project.Project
	Result  Result
	Err     error
	// Cached is true when the result was replayed from the cache rather than run.
	Cached bool
	// Skipped is true when the project did not run because a dependency failed.
	Skipped bool
	// NoTask is true when the project does not define the requested task, so
	// there was nothing to run. It is not a failure.
	NoTask bool
	// Duration is the wall-clock time the task took this run, near zero for a
	// cached replay or a skipped project.
	Duration time.Duration
}

// RunRequest describes a task run across a set of projects.
type RunRequest struct {
	Runner   Runner
	Graph    *graph.Graph
	Projects []project.Project
	Task     string
	Limit    int
	// Timeout bounds how long each project's task may run. Zero means no limit.
	Timeout time.Duration
	// ContinueOnFailure keeps running a project's task even when a dependency
	// failed or was skipped, instead of skipping the dependent. Dependencies still
	// finish first; only the short-circuit is lifted.
	ContinueOnFailure bool
	// Cache and Keys are optional. When Cache is nil, every project runs.
	Cache CacheStore
	Keys  map[string]string
	// Report, when set, is called with each project's result as it finishes. It
	// may be called concurrently from several goroutines.
	Report func(ProjectResult)
	// Start, when set, is called just before a project's task runs. It fires only
	// for tasks that execute, not for cache replays or skips, and may be called
	// concurrently from several goroutines.
	Start func(project.Project)
	// Stream, when set, returns the writer a project's task output is streamed to
	// live, in addition to being captured. It is called once per executed task and
	// must return a writer safe to use while other tasks stream concurrently.
	Stream func(project.Project) io.Writer
}

// Run executes the task on each project in req.Projects. A project starts only
// after all of its in-set dependencies finish, so dependencies complete before
// their dependents. Independent projects run concurrently, bounded by Limit.
// When a cache is configured, a project whose key is present is replayed from
// the cache instead of run. Results are returned in the input order.
func Run(ctx context.Context, req RunRequest) []ProjectResult {
	limit := max(req.Limit, 1)

	done := make(map[string]chan struct{}, len(req.Projects))
	for _, p := range req.Projects {
		done[p.Name] = make(chan struct{})
	}

	slots := make(chan struct{}, limit)
	results := make([]ProjectResult, len(req.Projects))

	var mu sync.Mutex
	statuses := make(map[string]Status, len(req.Projects))

	var wg sync.WaitGroup
	for i, p := range req.Projects {
		wg.Go(func() {
			waitForDependencies(req.Graph, p, done)

			if !req.ContinueOnFailure && dependencyBroke(req.Graph, p, &mu, statuses, done) {
				results[i] = ProjectResult{Project: p, Skipped: true}
				record(&mu, statuses, p.Name, results[i].Status())
				report(req, results[i])
				close(done[p.Name])
				return
			}

			slots <- struct{}{}
			start := time.Now()
			result := runOne(ctx, req, p)
			result.Duration = time.Since(start)
			<-slots

			results[i] = result
			record(&mu, statuses, p.Name, result.Status())
			report(req, results[i])
			close(done[p.Name])
		})
	}

	wg.Wait()
	return results
}

// dependencyBroke reports whether any in-set dependency of p failed or was
// skipped. It is called after p's dependencies have finished.
func dependencyBroke(g *graph.Graph, p project.Project, mu *sync.Mutex, statuses map[string]Status, done map[string]chan struct{}) bool {
	mu.Lock()
	defer mu.Unlock()
	for _, dep := range g.Dependencies(p.Name) {
		if _, inSet := done[dep]; !inSet {
			continue
		}
		if !statuses[dep].Succeeded() {
			return true
		}
	}
	return false
}

func record(mu *sync.Mutex, statuses map[string]Status, name string, s Status) {
	mu.Lock()
	statuses[name] = s
	mu.Unlock()
}

// report hands a finished project's result to the optional observer.
func report(req RunRequest, result ProjectResult) {
	if req.Report != nil {
		req.Report(result)
	}
}

// runOne replays a cached result when available, otherwise runs the task and
// stores a successful result.
func runOne(ctx context.Context, req RunRequest, p project.Project) ProjectResult {
	if _, ok := ResolveCommand(p, req.Task); !ok {
		return ProjectResult{Project: p, NoTask: true}
	}

	// An always-run task takes the no-cache path: it is never replayed and its
	// result is never stored.
	store := req.Cache
	if p.AlwaysRuns(req.Task) {
		store = nil
	}

	key := req.Keys[p.Name]
	if store != nil {
		if cached, ok := store.Get(key); ok {
			if req.Stream != nil {
				out := req.Stream(p)
				_, _ = io.WriteString(out, cached.Output)
				flush(out)
			}
			return ProjectResult{Project: p, Result: cached, Cached: true}
		}
	}

	if req.Start != nil {
		req.Start(p)
	}

	if req.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, req.Timeout)
		defer cancel()
	}

	var out io.Writer
	if req.Stream != nil {
		out = req.Stream(p)
	}

	res, err := RunProjectTask(ctx, req.Runner, p, req.Task, out)
	flush(out)

	if store != nil && err == nil && res.ExitCode == 0 {
		// A failed cache write does not fail the task; the result still stands.
		_ = store.Put(key, res)
	}
	return ProjectResult{Project: p, Result: res, Err: err}
}

// flush drains any buffered output when the writer supports it, so a trailing
// line without a newline still reaches the sink. A nil writer is a no-op.
func flush(out io.Writer) {
	if flusher, ok := out.(interface{ Flush() error }); ok {
		_ = flusher.Flush()
	}
}

// waitForDependencies blocks until every dependency of p that is also in the
// run set has finished. Dependencies outside the run set are not awaited.
func waitForDependencies(g *graph.Graph, p project.Project, done map[string]chan struct{}) {
	for _, dep := range g.Dependencies(p.Name) {
		if ch, ok := done[dep]; ok {
			<-ch
		}
	}
}
