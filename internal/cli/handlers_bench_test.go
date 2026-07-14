package cli_test

import (
	"context"
	"io"
	"runtime"
	"testing"

	"github.com/ekkert/utilitas/internal/benchfixture"
	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/task"
)

// noopRunner returns success immediately, so RunRun measures the tool's own
// overhead rather than the cost of a real command.
type noopRunner struct{}

func (noopRunner) Run(context.Context, string, string) (task.Result, error) {
	return task.Result{}, nil
}

// handlerChanged is the changed-file set size the handler benchmarks use.
const handlerChanged = 50

func BenchmarkRunAffected(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		b.Run(ns.Name, func(b *testing.B) {
			fsys := benchfixture.DiskFS(b, ns.Spec)
			files := benchfixture.ChangedFiles(ns.Spec, handlerChanged)
			b.ReportAllocs()
			for b.Loop() {
				if err := cli.RunAffected(nil, fsys, files, io.Discard, false, true); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkRunVersion(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		b.Run(ns.Name, func(b *testing.B) {
			fsys := benchfixture.DiskFS(b, ns.Spec)
			commits := benchfixture.Commits(ns.Spec)
			b.ReportAllocs()
			for b.Loop() {
				if err := cli.RunVersion(nil, fsys, "main", commitsReturning(commits...), io.Discard, false, true, nil); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkRunRun(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		b.Run(ns.Name, func(b *testing.B) {
			fsys := benchfixture.DiskFS(b, ns.Spec)
			files := benchfixture.ChangedFiles(ns.Spec, handlerChanged)
			b.ReportAllocs()
			for b.Loop() {
				err := cli.RunRun(context.Background(), nil, fsys, files, noopRunner{}, nil, "build", runtime.NumCPU(), 0, false, io.Discard, true, true, false)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkRunRunLocalChange models the common case: a change touching a few
// independent projects, so the affected closure is small. Hashing then scales
// with the closure, not the workspace; the remaining cost is discovery.
func BenchmarkRunRunLocalChange(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		spec := ns.Spec
		spec.DepsPerProject = 0 // independent projects, so the change stays local
		b.Run(ns.Name, func(b *testing.B) {
			fsys := benchfixture.DiskFS(b, spec)
			files := benchfixture.ChangedFiles(spec, 3)
			b.ReportAllocs()
			for b.Loop() {
				err := cli.RunRun(context.Background(), nil, fsys, files, noopRunner{}, nil, "build", runtime.NumCPU(), 0, false, io.Discard, true, true, false)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
