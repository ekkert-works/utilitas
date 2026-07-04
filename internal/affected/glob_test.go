package affected

import "testing"

func TestGlobMatchesLiteralPath(t *testing.T) {
	if !matchesGlob("go.work", "go.work") {
		t.Error("a literal glob should match the identical path")
	}
	if matchesGlob("go.work", "go.mod") {
		t.Error("a literal glob should not match a different path")
	}
}

func TestGlobStarMatchesWithinOneSegment(t *testing.T) {
	if !matchesGlob("*.lock", "yarn.lock") {
		t.Error("a * glob should match within a single segment")
	}
	if matchesGlob("*.lock", "sub/yarn.lock") {
		t.Error("a * glob should not match across a path separator")
	}
}
