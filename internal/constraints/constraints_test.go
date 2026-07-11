package constraints_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/constraints"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

func mustBuild(t *testing.T, projects []project.Project) *graph.Graph {
	t.Helper()
	g, err := graph.Build(projects)
	require.NoError(t, err, "graph.Build() should succeed")
	return g
}

func TestCheckReturnsNoViolationsWithoutRules(t *testing.T) {
	projects := []project.Project{
		{Name: "web", Root: "apps/web", DependsOn: []string{"auth"}},
		{Name: "auth", Root: "libs/auth"},
	}
	g := mustBuild(t, projects)

	assert.Empty(t, constraints.Check(projects, g, nil), "Check with no rules should yield no violations")
}

func TestDenyRuleFlagsDirectDependency(t *testing.T) {
	projects := []project.Project{
		{Name: "auth", Root: "libs/auth", DependsOn: []string{"web"}},
		{Name: "web", Root: "apps/web"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "libs/**", Deny: []string{"apps/**"}}}

	violations := constraints.Check(projects, g, rules)

	require.Len(t, violations, 1)
	assert.Equal(t, "auth", violations[0].Source)
	assert.Equal(t, "web", violations[0].Target)
}

func TestDenyRuleFlagsTransitiveDependency(t *testing.T) {
	projects := []project.Project{
		{Name: "auth", Root: "libs/auth", DependsOn: []string{"shared"}},
		{Name: "shared", Root: "vendor/shared", DependsOn: []string{"web"}},
		{Name: "web", Root: "apps/web"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "libs/**", Deny: []string{"apps/**"}}}

	violations := constraints.Check(projects, g, rules)

	require.Len(t, violations, 1)
	assert.Equal(t, "auth", violations[0].Source)
	assert.Equal(t, "web", violations[0].Target)
}

func TestDenyRuleAllowsUnforbiddenDependency(t *testing.T) {
	projects := []project.Project{
		{Name: "auth", Root: "libs/auth", DependsOn: []string{"core"}},
		{Name: "core", Root: "libs/core"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "libs/**", Deny: []string{"apps/**"}}}

	assert.Empty(t, constraints.Check(projects, g, rules), "an unforbidden dependency should not be flagged")
}

func TestAllowRuleFlagsDependencyOutsideAllowlist(t *testing.T) {
	projects := []project.Project{
		{Name: "auth", Root: "libs/auth", DependsOn: []string{"web"}},
		{Name: "web", Root: "apps/web"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "libs/**", Allow: []string{"libs/**", "utils/**"}}}

	violations := constraints.Check(projects, g, rules)

	require.Len(t, violations, 1)
	assert.Equal(t, "auth", violations[0].Source)
	assert.Equal(t, "web", violations[0].Target)
}

func TestAllowRuleAllowsClosureWithinAllowlist(t *testing.T) {
	projects := []project.Project{
		{Name: "auth", Root: "libs/auth", DependsOn: []string{"core"}},
		{Name: "core", Root: "libs/core", DependsOn: []string{"util"}},
		{Name: "util", Root: "utils/util"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "libs/**", Allow: []string{"libs/**", "utils/**"}}}

	assert.Empty(t, constraints.Check(projects, g, rules), "a closure within the allowlist should not be flagged")
}

func TestDenyOverridesAllowWithinRule(t *testing.T) {
	projects := []project.Project{
		{Name: "auth", Root: "libs/auth", DependsOn: []string{"experimental"}},
		{Name: "experimental", Root: "libs/experimental"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{
		Source: "libs/**",
		Allow:  []string{"libs/**"},
		Deny:   []string{"libs/experimental/**"},
	}}

	violations := constraints.Check(projects, g, rules)

	require.Len(t, violations, 1)
	assert.Equal(t, "experimental", violations[0].Target)
	assert.Contains(t, violations[0].Reason, "denied", "violation reason should cite the deny rule")
}

func TestSourceExcludedFromOwnClosure(t *testing.T) {
	projects := []project.Project{
		{Name: "web", Root: "apps/web"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "apps/**", Deny: []string{"apps/**"}}}

	assert.Empty(t, constraints.Check(projects, g, rules), "a source should not violate against its own closure")
}

func TestSourceGlobFlagsEachMatchingProject(t *testing.T) {
	projects := []project.Project{
		{Name: "authlib", Root: "libs/auth", DependsOn: []string{"web"}},
		{Name: "corelib", Root: "libs/core", DependsOn: []string{"web"}},
		{Name: "web", Root: "apps/web"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "libs/**", Deny: []string{"apps/**"}}}

	violations := constraints.Check(projects, g, rules)

	var got []string
	for _, v := range violations {
		got = append(got, v.Source+"->"+v.Target)
	}
	want := []string{"authlib->web", "corelib->web"}
	assert.Equal(t, want, got, "violations should be reported in order")
}

func TestSourceGlobMatchingNoProjectYieldsNoViolations(t *testing.T) {
	projects := []project.Project{
		{Name: "auth", Root: "libs/auth", DependsOn: []string{"core"}},
		{Name: "core", Root: "libs/core"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "apps/**", Deny: []string{"libs/**"}}}

	assert.Empty(t, constraints.Check(projects, g, rules), "a source matching nothing should yield no violations")
}
