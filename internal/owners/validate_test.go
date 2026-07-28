package owners_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/owners"
)

func TestValidateAcceptsWellFormedCodeowners(t *testing.T) {
	content := `
# ownership rules
*        @org/default
/docs/   @org/docs-team
*.go     @org/go-team @alice
`

	problems := owners.Validate(content)

	assert.Empty(t, problems)
}

// A pattern with no owner is the spec's way of leaving a path unowned, so it is
// a legal line rather than a problem.
func TestValidateAcceptsOwnerlessRule(t *testing.T) {
	content := "/apps/   @octocat\n/apps/github\n"

	problems := owners.Validate(content)

	assert.Empty(t, problems)
}

// An unsupported pattern makes the line invalid, so the resolver skips it. The
// validator reports it rather than letting it own nothing in silence.
func TestValidateReportsUnsupportedPatternWithLineNumber(t *testing.T) {
	content := "*   @org/default\n!vendor/   @org/vendor\nsrc/[a-z]*.go   @org/src\na***b   @org/star\n\\#hash   @org/hash\n"

	problems := owners.Validate(content)

	require.Len(t, problems, 4)
	for index, problem := range problems {
		assert.Equal(t, owners.UnsupportedPattern, problem.Kind)
		assert.Equalf(t, index+2, problem.Line, "problem %d line", index)
	}
}

func TestValidateFlagsInvalidOwnerToken(t *testing.T) {
	content := "*   alice\n"

	problems := owners.Validate(content)

	require.Len(t, problems, 1)
	assert.Equal(t, owners.InvalidOwner, problems[0].Kind)
	assert.Equal(t, "alice", problems[0].Owner)
	assert.Equal(t, 1, problems[0].Line)
}

func TestValidateAcceptsHandleTeamAndEmailOwners(t *testing.T) {
	content := "*.go   @alice @org/go-team dev@example.com\n"

	problems := owners.Validate(content)

	assert.Empty(t, problems)
}

func TestValidateFlagsRuleShadowedByLaterCatchAll(t *testing.T) {
	content := "/docs/   @org/docs-team\n*   @org/default\n"

	problems := owners.Validate(content)

	require.Len(t, problems, 1)
	assert.Equal(t, owners.Shadowed, problems[0].Kind)
	assert.Equal(t, 1, problems[0].Line)
	assert.Equal(t, "/docs/", problems[0].Pattern)
}

func TestValidateFlagsDuplicatePatternAsShadowed(t *testing.T) {
	content := "*.go   @org/first\n*.go   @org/second\n"

	problems := owners.Validate(content)

	require.Len(t, problems, 1)
	assert.Equal(t, owners.Shadowed, problems[0].Kind)
	assert.Equal(t, 1, problems[0].Line)
}

func TestValidateFlagsNestedDirectoryShadowedByBroaderPrefix(t *testing.T) {
	content := "/docs/api/   @org/api-team\n/docs/   @org/docs-team\n"

	problems := owners.Validate(content)

	require.Len(t, problems, 1)
	assert.Equal(t, owners.Shadowed, problems[0].Kind)
	assert.Equal(t, 1, problems[0].Line)
	assert.Equal(t, "/docs/api/", problems[0].Pattern)
}

func TestValidateFlagsNarrowerSuffixShadowedByBroaderSuffix(t *testing.T) {
	content := "*.min.go   @org/min\n*.go   @org/go\n"

	problems := owners.Validate(content)

	require.Len(t, problems, 1)
	assert.Equal(t, owners.Shadowed, problems[0].Kind)
	assert.Equal(t, 1, problems[0].Line)
	assert.Equal(t, "*.min.go", problems[0].Pattern)
}

// An unanchored pattern matches its directory at any depth, so it covers an
// anchored rule whose path runs through that directory.
func TestValidateFlagsAnchoredRuleShadowedByLaterAnyDepthRule(t *testing.T) {
	content := "docs/api/   @org/api-team\ndocs/   @org/docs-team\n"

	problems := owners.Validate(content)

	require.Len(t, problems, 1)
	assert.Equal(t, owners.Shadowed, problems[0].Kind)
	assert.Equal(t, 1, problems[0].Line)
	assert.Equal(t, "docs/api/", problems[0].Pattern)
}

// The reverse does not hold: the anchored rule never matches web/docs/x.md, so
// the unanchored rule stays reachable.
func TestValidateDoesNotFlagAnyDepthRuleShadowedByAnchoredRule(t *testing.T) {
	content := "docs/   @org/docs-team\n/docs/   @org/root-docs\n"

	problems := owners.Validate(content)

	assert.Empty(t, problems)
}

func TestValidateDoesNotFlagRuleShadowedByNarrowerDirectChildRule(t *testing.T) {
	content := "docs/   @org/docs-team\ndocs/*   @org/docs-index\n"

	problems := owners.Validate(content)

	assert.Empty(t, problems)
}

// Coverage reasons about catch-all, extension, and literal-path patterns only. A
// wildcard anywhere else makes the pattern cover nothing, so no rule is flagged.
func TestValidateTreatsWildcardPatternAsCoveringNothing(t *testing.T) {
	content := "apps/web/src/   @org/web\napps/*/src/   @org/apps\n"

	problems := owners.Validate(content)

	assert.Empty(t, problems)
}

func TestValidateDoesNotFlagIndependentPatterns(t *testing.T) {
	content := "*.go   @org/go-team\n/docs/   @org/docs-team\n*.md   @org/writers\n"

	problems := owners.Validate(content)

	assert.Empty(t, problems)
}

func TestValidateOrdersProblemsByLine(t *testing.T) {
	content := "!vendor/   @org/vendor\n*.go   bob\n\n/docs/   badowner\n"

	problems := owners.Validate(content)

	require.Len(t, problems, 3)
	assert.Equal(t, []int{1, 2, 4}, []int{problems[0].Line, problems[1].Line, problems[2].Line})
}
