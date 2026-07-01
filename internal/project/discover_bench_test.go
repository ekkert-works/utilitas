package project_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/benchfixture"
	"github.com/ekkert/utilitas/internal/project"
)

func BenchmarkDiscover(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		b.Run(ns.Name, func(b *testing.B) {
			fsys := benchfixture.DiskFS(b, ns.Spec)
			b.ReportAllocs()
			for b.Loop() {
				if _, err := project.Discover(fsys); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkWalkFiles walks a single project subtree, the unit hashFiles walks
// once per project.
func BenchmarkWalkFiles(b *testing.B) {
	spec := benchfixture.Specs()[1].Spec
	fsys := benchfixture.DiskFS(b, spec)
	root := benchfixture.Projects(spec)[0].Root

	b.ReportAllocs()
	for b.Loop() {
		if err := project.WalkFiles(fsys, root, func(string) error { return nil }); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkWalkFilesAllProjects reflects the real hashFiles usage: WalkFiles
// once per project across the workspace, which re-derives ancestor scopes each
// call.
func BenchmarkWalkFilesAllProjects(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		b.Run(ns.Name, func(b *testing.B) {
			fsys := benchfixture.DiskFS(b, ns.Spec)
			projects := benchfixture.Projects(ns.Spec)
			b.ReportAllocs()
			for b.Loop() {
				for _, p := range projects {
					if err := project.WalkFiles(fsys, p.Root, func(string) error { return nil }); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
