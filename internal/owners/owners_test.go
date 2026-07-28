package owners_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

// assertOwns checks a single-rule CODEOWNERS: every path in owned resolves to
// the rule's owner, and no path in notOwned resolves at all.
func assertOwns(t *testing.T, pattern string, owned, notOwned []string) {
	t.Helper()

	rules := owners.Parse(pattern + " @team\n")
	for _, filePath := range owned {
		got, ok := owners.Resolve(rules, filePath)
		assert.Truef(t, ok, "pattern %q should own %q", pattern, filePath)
		assert.Equalf(t, []string{"@team"}, got, "pattern %q owners of %q", pattern, filePath)
	}
	for _, filePath := range notOwned {
		_, ok := owners.Resolve(rules, filePath)
		assert.Falsef(t, ok, "pattern %q should not own %q", pattern, filePath)
	}
}

func TestResolveMatchesEveryPathForStar(t *testing.T) {
	assertOwns(t, "*", []string{"README.md", "a/b/c.go"}, nil)
}

func TestResolveMatchesExtensionAtAnyDepth(t *testing.T) {
	assertOwns(t, "*.js", []string{"a.js", "web/src/a.js"}, []string{"a.ts"})
}

func TestResolveAnchorsLeadingSlashToRoot(t *testing.T) {
	assertOwns(t, "/docs/", []string{"docs/x.md", "docs/api/y.md"}, []string{"web/docs/x.md"})
}

// A trailing "*" matches one path segment and never descends, so docs/* owns a
// file directly in docs but not one in a subdirectory of it.
func TestResolveLimitsTrailingStarToDirectChildren(t *testing.T) {
	assertOwns(t, "docs/*", []string{"docs/getting-started.md"}, []string{"docs/build-app/troubleshooting.md"})
}

// A pattern whose only slash is its last one is not anchored, so it names a
// directory at any depth.
func TestResolveMatchesDirectoryPatternAtAnyDepth(t *testing.T) {
	assertOwns(t, "apps/", []string{"apps/a.go", "web/apps/a.go"}, []string{"web/other/a.go"})
}

func TestResolveDoesNotMatchDirectoryPatternAgainstFileOfSameName(t *testing.T) {
	assertOwns(t, "apps/", nil, []string{"apps", "web/apps"})
}

func TestResolveAnchorsInnerSlashWithoutLeadingSlash(t *testing.T) {
	assertOwns(t, "docs/api/", []string{"docs/api/x.md"}, []string{"web/docs/api/x.md"})
}

func TestResolveMatchesMidPathWildcardSegment(t *testing.T) {
	assertOwns(t, "apps/*/src/", []string{"apps/web/src/a.ts"}, []string{"apps/web/lib/a.ts"})
}

func TestResolveMatchesDoubleStarAtAnyDepth(t *testing.T) {
	assertOwns(t, "**/logs", []string{"build/logs/x.txt", "deeply/nested/logs/y.txt"}, []string{"build/out/x.txt"})
}

// A literal last segment may name a directory, so it owns the path itself and
// everything below it.
func TestResolveExtendsLiteralLastSegmentToSubtree(t *testing.T) {
	assertOwns(t, "/apps/github", []string{"apps/github", "apps/github/x/y.md"}, []string{"apps/other/y.md"})
}

func TestResolveMatchesSingleCharacterWildcard(t *testing.T) {
	assertOwns(t, "docs/v?.md", []string{"docs/v1.md"}, []string{"docs/v10.md"})
}

// The spec excludes negation, character ranges, three consecutive asterisks, and
// an escaped leading "#" from the gitignore syntax CODEOWNERS borrows, and skips
// any line whose syntax is invalid.
func TestParseSkipsUnsupportedPatterns(t *testing.T) {
	for _, pattern := range []string{"!vendor/", "src/[a-z]*.go", "src/[!a-z]*.go", "a***b", `\#hash`} {
		rules := owners.Parse(pattern + " @team\n")

		assert.Emptyf(t, rules, "Parse(%q) should skip the line", pattern)
	}
}

func TestResolveFallsBackToEarlierRuleWhenLineIsSkipped(t *testing.T) {
	rules := owners.Parse("*\t@org/default\n!vendor/\t@org/vendor\n")

	got, ok := owners.Resolve(rules, "vendor/x.go")

	require.True(t, ok, "the earlier rule should still own the path")
	assert.Equal(t, []string{"@org/default"}, got)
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

// Resolve compiles the pattern itself, so a caller may build a Rule without
// going through Parse.
func TestResolveMatchesHandBuiltRule(t *testing.T) {
	rules := []owners.Rule{{Pattern: "apps/", Owners: []string{"@team"}}}

	got, ok := owners.Resolve(rules, "web/apps/a.go")

	require.True(t, ok, "a hand-built rule should match")
	assert.Equal(t, []string{"@team"}, got)
}

// A pattern with no owner is how the spec leaves a subdirectory unowned, so the
// rule matches and carries no owner.
func TestResolveReturnsNoOwnersForOwnerlessRule(t *testing.T) {
	rules := owners.Parse("/apps/\t@octocat\n/apps/github\n")

	got, ok := owners.Resolve(rules, "apps/github/main.go")

	require.True(t, ok, "the ownerless rule should be the last match")
	assert.Empty(t, got)
}

func TestResolveReportsNoMatch(t *testing.T) {
	rules := []owners.Rule{{Pattern: "/docs/", Owners: []string{"@org/docs-team"}}}

	_, ok := owners.Resolve(rules, "src/main.go")
	assert.False(t, ok, "Resolve reported an owner for a path no rule matches")
}
