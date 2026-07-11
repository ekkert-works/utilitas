package graph_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/benchfixture"
	"github.com/ekkert/utilitas/internal/graph"
)

func BenchmarkBuild(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		projects := benchfixture.Projects(ns.Spec)
		b.Run(ns.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := graph.Build(projects); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkTopologicalOrder(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		g, err := benchfixture.Graph(ns.Spec)
		require.NoError(b, err)
		b.Run(ns.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = g.TopologicalOrder()
			}
		})
	}
}
