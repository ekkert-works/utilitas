package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveChangeSourceDefaultsToBranch(t *testing.T) {
	source, err := resolveChangeSource(changeSourceFlags{})
	require.NoError(t, err)
	assert.Equal(t, sourceBranch, source)
}

func TestResolveChangeSourceSelectsSingleSource(t *testing.T) {
	cases := []struct {
		name  string
		flags changeSourceFlags
		want  changeSource
	}{
		{"files", changeSourceFlags{files: []string{"a.go"}}, sourceFiles},
		{"committed", changeSourceFlags{committed: true}, sourceCommitted},
		{"staged", changeSourceFlags{staged: true}, sourceStaged},
		{"uncommitted", changeSourceFlags{uncommitted: true}, sourceUncommitted},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := resolveChangeSource(c.flags)
			require.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
}

func TestResolveChangeSourceRejectsMultipleSelectors(t *testing.T) {
	cases := []struct {
		name  string
		flags changeSourceFlags
	}{
		{"files and staged", changeSourceFlags{files: []string{"a.go"}, staged: true}},
		{"committed and staged", changeSourceFlags{committed: true, staged: true}},
		{"staged and uncommitted", changeSourceFlags{staged: true, uncommitted: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := resolveChangeSource(c.flags)
			assert.Errorf(t, err, "resolveChangeSource(%s) should error", c.name)
		})
	}
}

func TestResolveChangeSourceValidatesBaseFlagCompatibility(t *testing.T) {
	cases := []struct {
		name    string
		flags   changeSourceFlags
		wantErr bool
	}{
		{"files with base", changeSourceFlags{files: []string{"a.go"}, base: "develop"}, true},
		{"files with to", changeSourceFlags{files: []string{"a.go"}, to: "HEAD"}, true},
		{"staged with base", changeSourceFlags{staged: true, base: "develop"}, true},
		{"staged with to", changeSourceFlags{staged: true, to: "HEAD"}, true},
		{"committed with to", changeSourceFlags{committed: true, to: "HEAD"}, true},
		{"committed with base", changeSourceFlags{committed: true, base: "develop"}, false},
		{"branch with base and to", changeSourceFlags{base: "develop", to: "HEAD"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := resolveChangeSource(c.flags)
			if c.wantErr {
				assert.Errorf(t, err, "resolveChangeSource(%s) should error", c.name)
			} else {
				assert.NoErrorf(t, err, "resolveChangeSource(%s) should not error", c.name)
			}
		})
	}
}
