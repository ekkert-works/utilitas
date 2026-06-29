package task

import (
	"sync"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// ProjectResult is the outcome of running a task for one project.
type ProjectResult struct {
	Project project.Project
	Result  Result
	Err     error
}

// Run executes taskName on each of the given projects. A project starts only
// after all of its in-run-set dependencies finish, so dependencies complete
// before their dependents. Independent projects run concurrently, bounded by
// limit. Results are returned in the input order.
func Run(runner Runner, g *graph.Graph, toRun []project.Project, taskName string, limit int) []ProjectResult {
	if limit < 1 {
		limit = 1
	}

	done := make(map[string]chan struct{}, len(toRun))
	for _, p := range toRun {
		done[p.Name] = make(chan struct{})
	}

	slots := make(chan struct{}, limit)
	results := make([]ProjectResult, len(toRun))
	var wg sync.WaitGroup

	for i, p := range toRun {
		wg.Go(func() {
			waitForDependencies(g, p, done)

			slots <- struct{}{}
			res, err := RunProjectTask(runner, p, taskName)
			<-slots

			results[i] = ProjectResult{Project: p, Result: res, Err: err}
			close(done[p.Name])
		})
	}

	wg.Wait()
	return results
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
