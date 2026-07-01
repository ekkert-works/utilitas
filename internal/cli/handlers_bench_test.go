package cli_test

import (
	"context"
	"fmt"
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
				if err := cli.RunAffected(nil, fsys, files, io.Discard, false); err != nil {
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
				if err := cli.RunVersion(nil, fsys, commits, io.Discard, false); err != nil {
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
				err := cli.RunRun(context.Background(), nil, fsys, files, noopRunner{}, nil, "build", runtime.NumCPU(), 0, io.Discard, true, false)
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
	for _, count := range []int{100, 1000} {
		spec := benchfixture.Spec{Projects: count, FilesPerProject: 50, FileBytes: 256, DepsPerProject: 0}
		b.Run(fmt.Sprintf("projects=%d", count), func(b *testing.B) {
			fsys := benchfixture.DiskFS(b, spec)
			files := benchfixture.ChangedFiles(spec, 3)
			b.ReportAllocs()
			for b.Loop() {
				err := cli.RunRun(context.Background(), nil, fsys, files, noopRunner{}, nil, "build", runtime.NumCPU(), 0, io.Discard, true, false)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
