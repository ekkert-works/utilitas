package affected_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/project"
)

func TestMapsFileToNearestEnclosingProject(t *testing.T) {
	projects := []project.Project{
		{Name: "root", Root: "."},
		{Name: "api", Root: "services/api"},
		{Name: "lib", Root: "services/api/lib"},
	}

	cases := []struct {
		file string
		want string
	}{
		{"services/api/lib/util.go", "lib"},
		{"services/api/main.go", "api"},
		{"README.md", "root"},
	}
	for _, tc := range cases {
		owner, ok := affected.OwningProject(projects, tc.file)
		if !ok || owner.Name != tc.want {
			t.Errorf("OwningProject(%q) = (%q, %v), want %q", tc.file, owner.Name, ok, tc.want)
		}
	}
}

func TestProjectWithChangedFilesIsAffected(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Root: "services/api"},
		{Name: "web", Root: "web"},
		{Name: "db", Root: "services/db"},
	}
	changed := []string{"services/api/main.go", "web/index.js"}

	got := affected.DirectlyAffected(projects, changed)
	want := []string{"api", "web"}
	if !equalStrings(got, want) {
		t.Errorf("DirectlyAffected = %v, want %v", got, want)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestFileOutsideAnyProjectHasNoOwner(t *testing.T) {
	projects := []project.Project{{Name: "api", Root: "services/api"}}

	if _, ok := affected.OwningProject(projects, "docs/readme.md"); ok {
		t.Error("OwningProject returned an owner for a file outside every project")
	}
}
