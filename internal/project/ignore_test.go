package project

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGitignoreMatching(t *testing.T) {
	cases := []struct {
		name     string
		patterns string
		path     string
		isDir    bool
		want     bool
	}{
		{"unanchored name matches at any depth", "node_modules/\n", "web/node_modules", true, true},
		{"directory-only pattern ignores a file of that name", "node_modules/\n", "web/node_modules", false, false},
		{"plain name matches a file too", "node_modules\n", "web/node_modules", false, true},
		{"comments and blank lines are skipped", "# deps\n\nnode_modules/\n", "node_modules", true, true},
		{"unmatched path is kept", "node_modules/\n", "web", true, false},

		{"embedded slash anchors to that path", "tools/vendor/\n", "tools/vendor", true, true},
		{"embedded slash does not match the same name elsewhere", "tools/vendor/\n", "other/vendor", true, false},
		{"leading slash anchors to the root", "/dist\n", "dist", true, true},
		{"leading slash does not match a nested path", "/dist\n", "web/dist", true, false},

		{"glob matches within a segment", "gen-*/\n", "gen-api", true, true},
		{"unanchored glob matches the base name", "gen-*\n", "pkg/gen-api", true, true},
		{"anchored glob matches one level", "build/*\n", "build/output", true, true},
		{"anchored glob does not cross a slash", "build/*\n", "build/a/b", true, false},

		{"leading doublestar matches at any depth", "**/coverage/\n", "web/test/coverage", true, true},

		{"trailing doublestar matches contents", "build/**\n", "build/output", true, true},
		{"trailing doublestar matches deep contents", "build/**\n", "build/a/b", true, true},
		{"trailing doublestar keeps the directory itself", "build/**\n", "build", true, false},
		{"trailing doublestar is anchored to the root", "build/**\n", "x/build/y", true, false},
		{"any-depth trailing doublestar matches nested contents", "**/cache/**\n", "a/cache/b", true, true},
		{"any-depth trailing doublestar keeps the directory itself", "**/cache/**\n", "a/cache", true, false},

		{"negation re-includes a matched name", "secret*\n!secret-public\n", "secret-public", true, false},
		{"negation leaves other matches ignored", "secret*\n!secret-public\n", "secret-private", true, true},
		{"the last matching pattern wins", "!build\nbuild\n", "build", true, true},
		{"an escaped bang is a literal name", "\\!keep\n", "!keep", true, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseGitignore([]byte(tc.patterns)).ignores(tc.path, tc.isDir)
			assert.Equalf(t, tc.want, got, "ignores(%q, isDir=%v) with %q", tc.path, tc.isDir, tc.patterns)
		})
	}
}
