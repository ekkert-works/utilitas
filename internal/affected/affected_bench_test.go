package affected_test

import (
	"testing"

	"github.com/stretchr/testify/require"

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
		require.NoError(b, err)
		files := benchfixture.ChangedFiles(ns.Spec, changedCount)
		b.Run(ns.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = affected.Affected(projects, g, files, nil)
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

// BenchmarkOwnerIndexLookup measures a single owner resolution against a
// prebuilt index, the per-file cost DirectlyAffected pays. It should be flat in
// the project count, unlike the former linear scan.
func BenchmarkOwnerIndexLookup(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		index := affected.NewOwnerIndex(benchfixture.Projects(ns.Spec))
		file := benchfixture.ChangedFiles(ns.Spec, 1)[0]
		b.Run(ns.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				sinkProject, sinkFound = index.Owner(file)
			}
		})
	}
}
