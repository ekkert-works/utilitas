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

func TestGlobTrailingDoubleStarMatchesAnyDepth(t *testing.T) {
	if !matchesGlob(".github/workflows/**", ".github/workflows/ci.yml") {
		t.Error("a trailing ** should match a file directly below its prefix")
	}
	if !matchesGlob(".github/workflows/**", ".github/workflows/nested/deploy.yml") {
		t.Error("a trailing ** should match a file nested below its prefix")
	}
	if matchesGlob(".github/workflows/**", ".github/README.md") {
		t.Error("a trailing ** should not match outside its prefix")
	}
}

func TestGlobLeadingDoubleStarMatchesAnyDepth(t *testing.T) {
	if !matchesGlob("**/package-lock.json", "package-lock.json") {
		t.Error("a leading **/ should match the file at the root")
	}
	if !matchesGlob("**/package-lock.json", "services/api/package-lock.json") {
		t.Error("a leading **/ should match the file nested at any depth")
	}
	if matchesGlob("**/package-lock.json", "package.json") {
		t.Error("a leading **/ should still require the trailing segment to match")
	}
}

func TestGlobBareDoubleStarMatchesEveryPath(t *testing.T) {
	for _, filePath := range []string{"go.mod", "services/api/main.go", "a/b/c/d.txt"} {
		if !matchesGlob("**", filePath) {
			t.Errorf("a bare ** should match %q", filePath)
		}
	}
}
