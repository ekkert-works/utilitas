package glob

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMatchLiteralPath(t *testing.T) {
	assert.True(t, Match("go.work", "go.work"), "a literal glob should match the identical path")
	assert.False(t, Match("go.work", "go.mod"), "a literal glob should not match a different path")
}

func TestMatchStarWithinOneSegment(t *testing.T) {
	assert.True(t, Match("*.lock", "yarn.lock"), "a * glob should match within a single segment")
	assert.False(t, Match("*.lock", "sub/yarn.lock"), "a * glob should not match across a path separator")
}

func TestMatchTrailingDoubleStarAnyDepth(t *testing.T) {
	assert.True(t, Match(".github/workflows/**", ".github/workflows/ci.yml"), "a trailing ** should match a file directly below its prefix")
	assert.True(t, Match(".github/workflows/**", ".github/workflows/nested/deploy.yml"), "a trailing ** should match a file nested below its prefix")
	assert.False(t, Match(".github/workflows/**", ".github/README.md"), "a trailing ** should not match outside its prefix")
}

func TestMatchLeadingDoubleStarAnyDepth(t *testing.T) {
	assert.True(t, Match("**/package-lock.json", "package-lock.json"), "a leading **/ should match the file at the root")
	assert.True(t, Match("**/package-lock.json", "services/api/package-lock.json"), "a leading **/ should match the file nested at any depth")
	assert.False(t, Match("**/package-lock.json", "package.json"), "a leading **/ should still require the trailing segment to match")
}

func TestMatchBareDoubleStarEveryPath(t *testing.T) {
	for _, filePath := range []string{"go.mod", "services/api/main.go", "a/b/c/d.txt"} {
		assert.Truef(t, Match("**", filePath), "a bare ** should match %q", filePath)
	}
}
