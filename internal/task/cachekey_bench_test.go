package task

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/benchfixture"
)

var sinkHash string

// BenchmarkHashFiles hashes a single project's files, the unit CacheKeys hashes
// per project.
func BenchmarkHashFiles(b *testing.B) {
	spec := benchfixture.Specs()[1].Spec
	fsys := benchfixture.DiskFS(b, spec)
	root := benchfixture.Projects(spec)[0].Root

	b.ReportAllocs()
	for b.Loop() {
		h, err := hashFiles(fsys, root)
		if err != nil {
			b.Fatal(err)
		}
		sinkHash = h
	}
}

// BenchmarkCacheKeys measures the full per-run key computation: hashing every
// project's files and folding in dependency keys in topological order. This is
// the cost a cache-hit run still pays today.
func BenchmarkCacheKeys(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		b.Run(ns.Name, func(b *testing.B) {
			fsys := benchfixture.DiskFS(b, ns.Spec)
			projects := benchfixture.Projects(ns.Spec)
			g, err := benchfixture.Graph(ns.Spec)
			require.NoError(b, err)
			b.ReportAllocs()
			for b.Loop() {
				if _, err := CacheKeys(fsys, g, projects, "build"); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
