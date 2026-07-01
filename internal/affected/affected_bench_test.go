package affected_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/benchfixture"
	"github.com/ekkert/utilitas/internal/project"
)

// changedCount is the size of the changed-file set used by the affected
// benchmarks, held fixed so the per-size numbers isolate the project-count axis.
const changedCount = 50

func BenchmarkAffected(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		projects := benchfixture.Projects(ns.Spec)
		g, err := benchfixture.Graph(ns.Spec)
		if err != nil {
			b.Fatal(err)
		}
		files := benchfixture.ChangedFiles(ns.Spec, changedCount)
		b.Run(ns.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = affected.Affected(projects, g, files)
			}
		})
	}
}

func BenchmarkDirectlyAffected(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		projects := benchfixture.Projects(ns.Spec)
		files := benchfixture.ChangedFiles(ns.Spec, changedCount)
		b.Run(ns.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = affected.DirectlyAffected(projects, files)
			}
		})
	}
}

var (
	sinkProject project.Project
	sinkFound   bool
)

// BenchmarkOwningProject isolates the per-file linear scan over all projects on
// a single deeply nested path, the worst case for the deepest-enclosing rule.
func BenchmarkOwningProject(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		projects := benchfixture.Projects(ns.Spec)
		file := benchfixture.ChangedFiles(ns.Spec, 1)[0]
		b.Run(ns.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				sinkProject, sinkFound = affected.OwningProject(projects, file)
			}
		})
	}
}
