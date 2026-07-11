package version_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ekkert/utilitas/internal/version"
)

func TestParseBumpFromConventionalCommit(t *testing.T) {
	cases := []struct {
		subject string
		want    version.Bump
	}{
		{"feat: add a thing", version.Minor},
		{"feat(api): add a scoped thing", version.Minor},
		{"fix: correct a bug", version.Patch},
		{"fix(db): scoped fix", version.Patch},
		{"feat(api)!: breaking change", version.Major},
		{"fix!: urgent breaking change", version.Major},
		{"chore: tidy up", version.None},
		{"docs(readme): update", version.None},
		{"not a conventional commit", version.None},
	}

	for _, tc := range cases {
		assert.Equalf(t, tc.want, version.ParseBump(tc.subject, ""), "ParseBump(%q)", tc.subject)
	}
}

func TestParseBumpHonorsBreakingChangeFooter(t *testing.T) {
	body := "Add pagination to list endpoints.\n\nBREAKING CHANGE: list endpoints now require a cursor."
	assert.Equal(t, version.Major, version.ParseBump("feat: paginate lists", body), "a BREAKING CHANGE footer should force Major")
}

func TestParseBumpHonorsHyphenatedBreakingChangeFooter(t *testing.T) {
	body := "BREAKING-CHANGE: config keys were renamed."
	assert.Equal(t, version.Major, version.ParseBump("fix: rename config keys", body), "a BREAKING-CHANGE footer should force Major")
}

func TestParseBumpIgnoresNonFooterBreakingMention(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"lowercase mention", "This is not a breaking change: promise."},
		{"uppercase not at line start", "See the note here: BREAKING CHANGE: nope."},
	}

	for _, tc := range cases {
		assert.Equalf(t, version.Minor, version.ParseBump("feat: a change", tc.body), "%s: no footer so Minor", tc.name)
	}
}

func TestIncrementBySemverBump(t *testing.T) {
	cases := []struct {
		current string
		bump    version.Bump
		want    string
	}{
		{"1.2.3", version.Major, "2.0.0"},
		{"1.2.3", version.Minor, "1.3.0"},
		{"1.2.3", version.Patch, "1.2.4"},
		{"1.2.3", version.None, "1.2.3"},
		{"v0.1.0", version.Minor, "v0.2.0"},
	}

	for _, tc := range cases {
		got, err := version.Increment(tc.current, tc.bump)
		if !assert.NoErrorf(t, err, "Increment(%q, %v)", tc.current, tc.bump) {
			continue
		}
		assert.Equalf(t, tc.want, got, "Increment(%q, %v)", tc.current, tc.bump)
	}
}

func TestIncrementRejectsInvalidVersion(t *testing.T) {
	_, err := version.Increment("not-a-version", version.Patch)
	assert.Error(t, err, "expected an error for an invalid version")
}

func TestHighestBumpWins(t *testing.T) {
	assert.Equal(t, version.Minor, version.HighestBump([]string{"fix: a", "feat: b", "chore: c"}), "highest of patch,minor,none is Minor")
	assert.Equal(t, version.Major, version.HighestBump([]string{"fix: a", "feat!: b"}), "highest of patch,major is Major")
	assert.Equal(t, version.None, version.HighestBump(nil), "no commits is None")
}
