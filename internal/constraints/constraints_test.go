package constraints_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/constraints"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

func mustBuild(t *testing.T, projects []project.Project) *graph.Graph {
	t.Helper()
	g, err := graph.Build(projects)
	if err != nil {
		t.Fatalf("graph.Build() = %v, want success", err)
	}
	return g
}

func TestCheckReturnsNoViolationsWithoutRules(t *testing.T) {
	projects := []project.Project{
		{Name: "web", Root: "apps/web", DependsOn: []string{"auth"}},
		{Name: "auth", Root: "libs/auth"},
	}
	g := mustBuild(t, projects)

	if violations := constraints.Check(projects, g, nil); len(violations) != 0 {
		t.Errorf("Check with no rules = %v, want no violations", violations)
	}
}

func TestDenyRuleFlagsDirectDependency(t *testing.T) {
	projects := []project.Project{
		{Name: "auth", Root: "libs/auth", DependsOn: []string{"web"}},
		{Name: "web", Root: "apps/web"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "libs/**", Deny: []string{"apps/**"}}}

	violations := constraints.Check(projects, g, rules)

	if len(violations) != 1 {
		t.Fatalf("Check() = %d violations, want 1: %v", len(violations), violations)
	}
	if violations[0].Source != "auth" || violations[0].Target != "web" {
		t.Errorf("violation = %+v, want source auth, target web", violations[0])
	}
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

	if len(violations) != 1 {
		t.Fatalf("Check() = %d violations, want 1: %v", len(violations), violations)
	}
	if violations[0].Source != "auth" || violations[0].Target != "web" {
		t.Errorf("violation = %+v, want source auth, target web (transitive)", violations[0])
	}
}

func TestDenyRuleAllowsUnforbiddenDependency(t *testing.T) {
	projects := []project.Project{
		{Name: "auth", Root: "libs/auth", DependsOn: []string{"core"}},
		{Name: "core", Root: "libs/core"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "libs/**", Deny: []string{"apps/**"}}}

	if violations := constraints.Check(projects, g, rules); len(violations) != 0 {
		t.Errorf("Check() = %v, want no violations", violations)
	}
}

func TestAllowRuleFlagsDependencyOutsideAllowlist(t *testing.T) {
	projects := []project.Project{
		{Name: "auth", Root: "libs/auth", DependsOn: []string{"web"}},
		{Name: "web", Root: "apps/web"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "libs/**", Allow: []string{"libs/**", "utils/**"}}}

	violations := constraints.Check(projects, g, rules)

	if len(violations) != 1 {
		t.Fatalf("Check() = %d violations, want 1: %v", len(violations), violations)
	}
	if violations[0].Source != "auth" || violations[0].Target != "web" {
		t.Errorf("violation = %+v, want source auth, target web", violations[0])
	}
}

func TestAllowRuleAllowsClosureWithinAllowlist(t *testing.T) {
	projects := []project.Project{
		{Name: "auth", Root: "libs/auth", DependsOn: []string{"core"}},
		{Name: "core", Root: "libs/core", DependsOn: []string{"util"}},
		{Name: "util", Root: "utils/util"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "libs/**", Allow: []string{"libs/**", "utils/**"}}}

	if violations := constraints.Check(projects, g, rules); len(violations) != 0 {
		t.Errorf("Check() = %v, want no violations", violations)
	}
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

	if len(violations) != 1 {
		t.Fatalf("Check() = %d violations, want 1: %v", len(violations), violations)
	}
	if violations[0].Target != "experimental" {
		t.Errorf("violation target = %q, want experimental", violations[0].Target)
	}
	if !strings.Contains(violations[0].Reason, "denied") {
		t.Errorf("violation reason = %q, want it to cite the deny rule", violations[0].Reason)
	}
}

func TestSourceExcludedFromOwnClosure(t *testing.T) {
	projects := []project.Project{
		{Name: "web", Root: "apps/web"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "apps/**", Deny: []string{"apps/**"}}}

	if violations := constraints.Check(projects, g, rules); len(violations) != 0 {
		t.Errorf("Check() = %v, want no self-violation", violations)
	}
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
	if !reflect.DeepEqual(got, want) {
		t.Errorf("violations = %v, want %v in order", got, want)
	}
}

func TestSourceGlobMatchingNoProjectYieldsNoViolations(t *testing.T) {
	projects := []project.Project{
		{Name: "auth", Root: "libs/auth", DependsOn: []string{"core"}},
		{Name: "core", Root: "libs/core"},
	}
	g := mustBuild(t, projects)
	rules := []project.ConstraintRule{{Source: "apps/**", Deny: []string{"libs/**"}}}

	if violations := constraints.Check(projects, g, rules); len(violations) != 0 {
		t.Errorf("Check() = %v, want no violations for a source matching nothing", violations)
	}
}
