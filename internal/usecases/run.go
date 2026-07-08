package usecases

import (
	"context"
	"io"
	"io/fs"
	"time"

	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

// RunInput carries everything the run use case needs: the workspace and change
// set to compute the affected projects, the runner and cache the tasks execute
// through, the task selectors, and the optional progress seams the caller wires
// to telemetry and live output.
type RunInput struct {
	FS                fs.FS
	ChangedFiles      []string
	Runner            task.Runner
	Cache             task.CacheStore
	Task              string
	Limit             int
	Timeout           time.Duration
	ContinueOnFailure bool
	IncludeAll        bool
	Start             func(project.Project)
	Report            func(task.ProjectResult)
	Stream            func(project.Project) io.Writer
}

// Run runs the task across the projects affected by the change set. It discovers
// the managed projects, builds their graph, selects the affected closure, hashes
// the cache keys over it, and runs the task with caching and parallelism. It
// returns one result per affected project. Progress is reported through the
// optional Start, Report, and Stream seams.
func Run(ctx context.Context, in RunInput) ([]task.ProjectResult, error) {
	projects, err := ListProjects(in.FS, in.IncludeAll)
	if err != nil {
		return nil, err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return nil, err
	}
	globalDependencies, err := project.ReadGlobalDependencies(in.FS)
	if err != nil {
		return nil, err
	}
	// Hash only what a run can touch: the affected projects and everything they
	// transitively depend on. A dependency's key folds into its dependents', so
	// the closure is enough for correct keys, and the untouched majority of a
	// large workspace is never read. See docs/adr/0006.
	affectedNames := affected.Affected(projects, g, in.ChangedFiles, globalDependencies)
	toRun := selectByName(projects, affectedNames)
	keys, err := task.CacheKeys(in.FS, g, selectByName(projects, g.DependencyClosure(affectedNames)), in.Task)
	if err != nil {
		return nil, err
	}
	return task.Run(ctx, task.RunRequest{
		Runner:            in.Runner,
		Graph:             g,
		Projects:          toRun,
		Task:              in.Task,
		Limit:             in.Limit,
		Timeout:           in.Timeout,
		ContinueOnFailure: in.ContinueOnFailure,
		Cache:             in.Cache,
		Keys:              keys,
		Start:             in.Start,
		Report:            in.Report,
		Stream:            in.Stream,
	}), nil
}

// selectByName returns the projects whose names are in want, in discovery order.
func selectByName(all []project.Project, want []string) []project.Project {
	wanted := make(map[string]bool, len(want))
	for _, name := range want {
		wanted[name] = true
	}

	var selected []project.Project
	for _, p := range all {
		if wanted[p.Name] {
			selected = append(selected, p)
		}
	}
	return selected
}
