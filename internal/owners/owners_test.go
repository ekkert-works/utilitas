package owners_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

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
	assert.Equal(t, want, rules)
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
		assert.Truef(t, ok, "Resolve(%q) should find an owner", tc.path)
		assert.Equalf(t, tc.want, got, "Resolve(%q)", tc.path)
	}
}

func TestResolveReportsNoMatch(t *testing.T) {
	rules := []owners.Rule{{Pattern: "/docs/", Owners: []string{"@org/docs-team"}}}

	_, ok := owners.Resolve(rules, "src/main.go")
	assert.False(t, ok, "Resolve reported an owner for a path no rule matches")
}
