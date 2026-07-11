package affected_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/graph"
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
		assert.Truef(t, ok, "OwningProject(%q) should find an owner", tc.file)
		assert.Equalf(t, tc.want, owner.Name, "OwningProject(%q) owner name", tc.file)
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
	assert.Equal(t, want, got)
}

func TestAffectedPropagatesToDependents(t *testing.T) {
	// web depends on api, api depends on db.
	fsys := fstest.MapFS{
		"db/go.mod":  &fstest.MapFile{Data: []byte("module example.com/db\n")},
		"api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n\nrequire example.com/db v0.0.0\n")},
		"web/go.mod": &fstest.MapFile{Data: []byte("module example.com/web\n\nrequire example.com/api v0.0.0\n")},
	}
	projects, err := project.Discover(fsys)
	require.NoError(t, err)
	g, err := graph.Build(projects)
	require.NoError(t, err)

	// A change in db reaches api (depends on db) and web (depends on api).
	got := affected.Affected(projects, g, []string{"db/schema.sql"}, nil)
	want := []string{"example.com/api", "example.com/db", "example.com/web"}
	assert.Equal(t, want, got)
}

func TestAffectedWithoutGlobalDependenciesUsesOwnership(t *testing.T) {
	// api and web are independent: neither requires the other.
	fsys := fstest.MapFS{
		"api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"web/go.mod": &fstest.MapFile{Data: []byte("module example.com/web\n")},
	}
	projects, err := project.Discover(fsys)
	require.NoError(t, err)
	g, err := graph.Build(projects)
	require.NoError(t, err)

	got := affected.Affected(projects, g, []string{"api/main.go"}, nil)
	want := []string{"example.com/api"}
	assert.Equal(t, want, got)
}

func TestAffectedByGlobalDependencyMarksEveryProject(t *testing.T) {
	// api and web are independent, and neither owns the root Dockerfile.
	fsys := fstest.MapFS{
		"api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"web/go.mod": &fstest.MapFile{Data: []byte("module example.com/web\n")},
	}
	projects, err := project.Discover(fsys)
	require.NoError(t, err)
	g, err := graph.Build(projects)
	require.NoError(t, err)

	got := affected.Affected(projects, g, []string{"Dockerfile"}, []string{"Dockerfile"})
	want := []string{"example.com/api", "example.com/web"}
	assert.Equal(t, want, got)
}

func TestAffectedIgnoresUnmatchedGlobalDependencies(t *testing.T) {
	// api and web are independent; the changed file matches no global glob.
	fsys := fstest.MapFS{
		"api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"web/go.mod": &fstest.MapFile{Data: []byte("module example.com/web\n")},
	}
	projects, err := project.Discover(fsys)
	require.NoError(t, err)
	g, err := graph.Build(projects)
	require.NoError(t, err)

	got := affected.Affected(projects, g, []string{"api/main.go"}, []string{"Dockerfile"})
	want := []string{"example.com/api"}
	assert.Equal(t, want, got)
}

func TestFileOutsideAnyProjectHasNoOwner(t *testing.T) {
	projects := []project.Project{{Name: "api", Root: "services/api"}}

	_, ok := affected.OwningProject(projects, "docs/readme.md")
	assert.False(t, ok, "OwningProject returned an owner for a file outside every project")
}
