package owners_test

import (
	"reflect"
	"testing"

	"github.com/ekkert/utilitas/internal/owners"
)

func TestParseOrdersRulesAndSkipsCommentsAndBlanks(t *testing.T) {
	content := `
# ownership rules
*        @org/default

/docs/   @org/docs-team
*.go     @org/go-team @alice
`

	rules := owners.Parse(content)

	want := []owners.Rule{
		{Pattern: "*", Owners: []string{"@org/default"}},
		{Pattern: "/docs/", Owners: []string{"@org/docs-team"}},
		{Pattern: "*.go", Owners: []string{"@org/go-team", "@alice"}},
	}
	if !reflect.DeepEqual(rules, want) {
		t.Errorf("Parse = %#v, want %#v", rules, want)
	}
}

func TestResolveUsesLastMatchingRule(t *testing.T) {
	rules := owners.Parse("*\t@org/default\n/docs/\t@org/docs-team\n*.go\t@org/go-team\n")

	cases := []struct {
		path string
		want []string
	}{
		{"services/api/main.go", []string{"@org/go-team"}},
		{"docs/readme.md", []string{"@org/docs-team"}},
		{"README.md", []string{"@org/default"}},
	}
	for _, tc := range cases {
		got, ok := owners.Resolve(rules, tc.path)
		if !ok || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Resolve(%q) = (%v, %v), want %v", tc.path, got, ok, tc.want)
		}
	}
}

func TestResolveReportsNoMatch(t *testing.T) {
	rules := []owners.Rule{{Pattern: "/docs/", Owners: []string{"@org/docs-team"}}}

	if _, ok := owners.Resolve(rules, "src/main.go"); ok {
		t.Error("Resolve reported an owner for a path no rule matches")
	}
}
