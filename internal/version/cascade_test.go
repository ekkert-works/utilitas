package version_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

func chainGraph(t *testing.T) *graph.Graph {
	t.Helper()
	// web depends on api, api depends on db.
	projects := []project.Project{
		{Name: "web", Language: project.Go, DependsOn: []string{"api"}},
		{Name: "api", Language: project.Go, DependsOn: []string{"db"}},
		{Name: "db", Language: project.Go},
	}
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return g
}

func TestCascadeMirrorsUpstreamBumpThroughChain(t *testing.T) {
	g := chainGraph(t)
	direct := map[string]version.Bump{
		"db":  version.Major,
		"api": version.None,
		"web": version.None,
	}

	effective := version.CascadeBumps(g, direct)

	for _, name := range []string{"db", "api", "web"} {
		if effective[name] != version.Major {
			t.Errorf("effective[%q] = %v, want Major mirrored from db", name, effective[name])
		}
	}
}

func TestCascadeTakesMaxOfOwnAndUpstream(t *testing.T) {
	g := chainGraph(t)
	direct := map[string]version.Bump{
		"db":  version.Patch,
		"api": version.Minor,
		"web": version.None,
	}

	effective := version.CascadeBumps(g, direct)

	if effective["api"] != version.Minor {
		t.Errorf("effective[api] = %v, want Minor (own minor beats upstream patch)", effective["api"])
	}
	if effective["web"] != version.Minor {
		t.Errorf("effective[web] = %v, want Minor mirrored from api", effective["web"])
	}
}
