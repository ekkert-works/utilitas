package task_test

import (
	"context"
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/benchfixture"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

// noopRunner returns success immediately, isolating the orchestration cost from
// the cost of the user's actual command.
type noopRunner struct{}

func (noopRunner) Run(context.Context, string, string) (task.Result, error) {
	return task.Result{ExitCode: 0}, nil
}

// hitCache reports every key as a hit, so Run replays instead of executing.
type hitCache struct{}

func (hitCache) Get(string) (task.Result, bool) { return task.Result{ExitCode: 0}, true }
func (hitCache) Put(string, task.Result) error  { return nil }

func runProjects(b *testing.B, count, deps int) ([]project.Project, *graph.Graph) {
	b.Helper()
	projects := benchfixture.Projects(benchfixture.Spec{Projects: count, DepsPerProject: deps})
	g, err := graph.Build(projects)
	require.NoError(b, err)
	return projects, g
}

func benchmarkRun(b *testing.B, deps int, cache task.CacheStore) {
	for _, count := range []int{100, 1000} {
		projects, g := runProjects(b, count, deps)
		b.Run(fmt.Sprintf("projects=%d", count), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				task.Run(context.Background(), task.RunRequest{
					Runner:   noopRunner{},
					Graph:    g,
					Projects: projects,
					Task:     "build",
					Limit:    runtime.NumCPU(),
					Cache:    cache,
				})
			}
		})
	}
}

// BenchmarkRunWide runs independent projects, the maximum-parallelism case.
func BenchmarkRunWide(b *testing.B) { benchmarkRun(b, 0, nil) }

// BenchmarkRunDeepChain runs a linear dependency chain, forcing serialization
// through waitForDependencies.
func BenchmarkRunDeepChain(b *testing.B) { benchmarkRun(b, 1, nil) }

// BenchmarkRunAllCacheHit measures the replay path: every project's key hits the
// cache, so the orchestration runs with zero real work.
func BenchmarkRunAllCacheHit(b *testing.B) { benchmarkRun(b, 0, hitCache{}) }
