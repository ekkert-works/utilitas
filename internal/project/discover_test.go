package project_test

import (
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/project"
)

func TestDiscoversGoProjectFromGoMod(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod": &fstest.MapFile{
			Data: []byte("module github.com/org/repo/services/api\n\ngo 1.26\n"),
		},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "github.com/org/repo/services/api", Language: project.Go, Root: "services/api", ManifestName: "github.com/org/repo/services/api"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestConfigOverridesNameAndAddsFields(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module github.com/org/repo/services/api\n")},
		"services/api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\nversion: 1.2.0\n")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "api", Language: project.Go, Root: "services/api", Version: "1.2.0", ManifestName: "github.com/org/repo/services/api"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestIgnoresDirectoriesWithoutManifest(t *testing.T) {
	fsys := fstest.MapFS{
		"docs/readme.md":   &fstest.MapFile{Data: []byte("# docs\n")},
		"scripts/build.sh": &fstest.MapFile{Data: []byte("echo build\n")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("Discover() = %#v, want no projects", projects)
	}
}

func TestDiscoverSkipsGitignoredDirectories(t *testing.T) {
	fsys := fstest.MapFS{
		".gitignore":                        &fstest.MapFile{Data: []byte("node_modules/\n")},
		"web/package.json":                  &fstest.MapFile{Data: []byte(`{"name": "@org/web"}`)},
		"web/node_modules/dep/package.json": &fstest.MapFile{Data: []byte(`{"name": "dep"}`)},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "@org/web", Language: project.Node, Root: "web", ManifestName: "@org/web"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestDiscoversProjectsAcrossLanguages(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module github.com/org/repo/services/api\n")},
		"web/package.json":           &fstest.MapFile{Data: []byte(`{"name": "@org/web", "version": "1.0.0"}`)},
		"jobs/worker/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"worker\"\nversion = \"0.1.0\"\n")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	// fs.WalkDir visits paths in lexical order: jobs, services, web.
	want := []project.Project{
		{Name: "worker", Language: project.Python, Root: "jobs/worker", ManifestName: "worker"},
		{Name: "github.com/org/repo/services/api", Language: project.Go, Root: "services/api", ManifestName: "github.com/org/repo/services/api"},
		{Name: "@org/web", Language: project.Node, Root: "web", ManifestName: "@org/web"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}
