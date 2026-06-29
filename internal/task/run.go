package task

import (
	"sync"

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
}

// RunRequest describes a task run across a set of projects.
type RunRequest struct {
	Runner   Runner
	Graph    *graph.Graph
	Projects []project.Project
	Task     string
	Limit    int
	// Cache and Keys are optional. When Cache is nil, every project runs.
	Cache CacheStore
	Keys  map[string]string
}

// Run executes the task on each project in req.Projects. A project starts only
// after all of its in-set dependencies finish, so dependencies complete before
// their dependents. Independent projects run concurrently, bounded by Limit.
// When a cache is configured, a project whose key is present is replayed from
// the cache instead of run. Results are returned in the input order.
func Run(req RunRequest) []ProjectResult {
	limit := max(req.Limit, 1)

	done := make(map[string]chan struct{}, len(req.Projects))
	for _, p := range req.Projects {
		done[p.Name] = make(chan struct{})
	}

	slots := make(chan struct{}, limit)
	results := make([]ProjectResult, len(req.Projects))
	var wg sync.WaitGroup

	for i, p := range req.Projects {
		wg.Go(func() {
			waitForDependencies(req.Graph, p, done)

			slots <- struct{}{}
			results[i] = runOne(req, p)
			<-slots

			close(done[p.Name])
		})
	}

	wg.Wait()
	return results
}

// runOne replays a cached result when available, otherwise runs the task and
// stores a successful result.
func runOne(req RunRequest, p project.Project) ProjectResult {
	key := req.Keys[p.Name]
	if req.Cache != nil {
		if cached, ok := req.Cache.Get(key); ok {
			return ProjectResult{Project: p, Result: cached, Cached: true}
		}
	}

	res, err := RunProjectTask(req.Runner, p, req.Task)
	if req.Cache != nil && err == nil && res.ExitCode == 0 {
		// A failed cache write does not fail the task; the result still stands.
		_ = req.Cache.Put(key, res)
	}
	return ProjectResult{Project: p, Result: res, Err: err}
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
