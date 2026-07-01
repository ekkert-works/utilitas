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
