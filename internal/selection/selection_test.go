package selection_test

import (
	"slices"
	"testing"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/selection"
)

// projectsNamed builds bare projects with the given names, in order.
func projectsNamed(names ...string) []project.Project {
	projects := make([]project.Project, len(names))
	for i, name := range names {
		projects[i] = project.Project{Name: name}
	}
	return projects
}

// selectedNames runs Select and returns the resulting names, failing the test on error.
func selectedNames(t *testing.T, projects []project.Project, includes, excludes []string) []string {
	t.Helper()
	selected, err := selection.Select(projects, includes, excludes)
	if err != nil {
		t.Fatalf("Select: %v", err)
	}
	names := make([]string, len(selected))
	for i, p := range selected {
		names[i] = p.Name
	}
	return names
}

func TestNoFiltersReturnsAllInOrder(t *testing.T) {
	projects := projectsNamed("web", "api", "db")

	got := selectedNames(t, projects, nil, nil)

	if !slices.Equal(got, []string{"web", "api", "db"}) {
		t.Errorf("Select with no filters = %v, want all in input order", got)
	}
}

func TestExactNameIncludeReturnsOnlyThatProject(t *testing.T) {
	projects := projectsNamed("web", "api", "db")

	got := selectedNames(t, projects, []string{"api"}, nil)

	if !slices.Equal(got, []string{"api"}) {
		t.Errorf("Select include api = %v, want [api]", got)
	}
}

func TestGlobIncludeReturnsAllMatching(t *testing.T) {
	projects := projectsNamed("web-app", "web-admin", "api")

	got := selectedNames(t, projects, []string{"web-*"}, nil)

	if !slices.Equal(got, []string{"web-app", "web-admin"}) {
		t.Errorf("Select include web-* = %v, want [web-app web-admin]", got)
	}
}

func TestMultipleIncludesUnionMatches(t *testing.T) {
	projects := projectsNamed("web", "api", "db")

	got := selectedNames(t, projects, []string{"web", "db"}, nil)

	if !slices.Equal(got, []string{"web", "db"}) {
		t.Errorf("Select include web,db = %v, want [web db]", got)
	}
}

func TestIncludeMatchingNothingReturnsEmpty(t *testing.T) {
	projects := projectsNamed("web", "api", "db")

	got := selectedNames(t, projects, []string{"nope-*"}, nil)

	if len(got) != 0 {
		t.Errorf("Select include nope-* = %v, want empty", got)
	}
}

func TestExcludeRemovesMatching(t *testing.T) {
	projects := projectsNamed("web", "api", "db")

	got := selectedNames(t, projects, nil, []string{"db"})

	if !slices.Equal(got, []string{"web", "api"}) {
		t.Errorf("Select exclude db = %v, want [web api]", got)
	}
}

func TestExcludeAppliedAfterInclude(t *testing.T) {
	projects := projectsNamed("web-app", "web-admin", "api")

	got := selectedNames(t, projects, []string{"web-*"}, []string{"web-admin"})

	if !slices.Equal(got, []string{"web-app"}) {
		t.Errorf("Select include web-* exclude web-admin = %v, want [web-app]", got)
	}
}

func TestMalformedGlobReturnsError(t *testing.T) {
	projects := projectsNamed("web", "api")

	if _, err := selection.Select(projects, []string{"web-["}, nil); err == nil {
		t.Error("Select with malformed include glob returned nil error, want error")
	}
	if _, err := selection.Select(projects, nil, []string{"web-["}); err == nil {
		t.Error("Select with malformed exclude glob returned nil error, want error")
	}
}
