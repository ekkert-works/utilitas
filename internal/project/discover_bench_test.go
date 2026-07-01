package project_test

import (
	"io/fs"
	"os"
	"testing"

	"github.com/ekkert/utilitas/internal/benchfixture"
	"github.com/ekkert/utilitas/internal/project"
)

// diskFS materializes the spec's workspace to a temporary directory and returns
// an fs.FS over it. A real on-disk tree has O(1) directory reads and real
// syscall cost, so the numbers reflect the tool rather than the fixture.
func diskFS(b *testing.B, spec benchfixture.Spec) fs.FS {
	b.Helper()
	dir := b.TempDir()
	if err := benchfixture.Materialize(dir, benchfixture.Workspace(spec)); err != nil {
		b.Fatal(err)
	}
	return os.DirFS(dir)
}

func BenchmarkDiscover(b *testing.B) {
	for _, ns := range benchfixture.Specs() {
		fsys := diskFS(b, ns.Spec)
		b.Run(ns.Name, func(b *testing.B) {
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
	fsys := diskFS(b, spec)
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
		fsys := diskFS(b, ns.Spec)
		projects := benchfixture.Projects(ns.Spec)
		b.Run(ns.Name, func(b *testing.B) {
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
