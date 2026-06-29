package task

import (
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// ProjectResult is the outcome of running a task for one project.
type ProjectResult struct {
	Project project.Project
	Result  Result
	Err     error
}

// Run executes taskName on each of the given projects, in dependency-first
// order, and returns a result per project.
func Run(runner Runner, g *graph.Graph, toRun []project.Project, taskName string) []ProjectResult {
	byName := make(map[string]project.Project, len(toRun))
	for _, p := range toRun {
		byName[p.Name] = p
	}

	var results []ProjectResult
	for _, name := range g.TopologicalOrder() {
		p, ok := byName[name]
		if !ok {
			continue
		}
		res, err := RunProjectTask(runner, p, taskName)
		results = append(results, ProjectResult{Project: p, Result: res, Err: err})
	}
	return results
}
