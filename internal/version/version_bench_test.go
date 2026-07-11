package version_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/benchfixture"
	"github.com/ekkert/utilitas/internal/version"
)

func BenchmarkPlan(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		projects := benchfixture.Projects(ns.Spec)
		g, err := benchfixture.Graph(ns.Spec)
		require.NoError(b, err)
		commits := benchfixture.Commits(ns.Spec)
		b.Run(ns.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := version.Plan(projects, g, commits); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkDirectBumps isolates commit-to-project attribution, the
// O(commits × files × projects) hotspot.
func BenchmarkDirectBumps(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		projects := benchfixture.Projects(ns.Spec)
		commits := benchfixture.Commits(ns.Spec)
		b.Run(ns.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = version.DirectBumps(projects, commits)
			}
		})
	}
}

var sinkBump version.Bump

func BenchmarkHighestBump(b *testing.B) {
	formats := []string{"feat: x", "fix: y", "chore: z", "feat(scope)!: w", "docs: d"}
	subjects := make([]string, 500)
	for i := range subjects {
		subjects[i] = formats[i%len(formats)]
	}

	b.ReportAllocs()
	for b.Loop() {
		sinkBump = version.HighestBump(subjects)
	}
}

func BenchmarkParseBump(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		sinkBump = version.ParseBump("feat(scope)!: breaking change to the api", "")
	}
}
