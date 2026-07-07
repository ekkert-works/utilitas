package glob

import "testing"

func TestMatchLiteralPath(t *testing.T) {
	if !Match("go.work", "go.work") {
		t.Error("a literal glob should match the identical path")
	}
	if Match("go.work", "go.mod") {
		t.Error("a literal glob should not match a different path")
	}
}

func TestMatchStarWithinOneSegment(t *testing.T) {
	if !Match("*.lock", "yarn.lock") {
		t.Error("a * glob should match within a single segment")
	}
	if Match("*.lock", "sub/yarn.lock") {
		t.Error("a * glob should not match across a path separator")
	}
}

func TestMatchTrailingDoubleStarAnyDepth(t *testing.T) {
	if !Match(".github/workflows/**", ".github/workflows/ci.yml") {
		t.Error("a trailing ** should match a file directly below its prefix")
	}
	if !Match(".github/workflows/**", ".github/workflows/nested/deploy.yml") {
		t.Error("a trailing ** should match a file nested below its prefix")
	}
	if Match(".github/workflows/**", ".github/README.md") {
		t.Error("a trailing ** should not match outside its prefix")
	}
}

func TestMatchLeadingDoubleStarAnyDepth(t *testing.T) {
	if !Match("**/package-lock.json", "package-lock.json") {
		t.Error("a leading **/ should match the file at the root")
	}
	if !Match("**/package-lock.json", "services/api/package-lock.json") {
		t.Error("a leading **/ should match the file nested at any depth")
	}
	if Match("**/package-lock.json", "package.json") {
		t.Error("a leading **/ should still require the trailing segment to match")
	}
}

func TestMatchBareDoubleStarEveryPath(t *testing.T) {
	for _, filePath := range []string{"go.mod", "services/api/main.go", "a/b/c/d.txt"} {
		if !Match("**", filePath) {
			t.Errorf("a bare ** should match %q", filePath)
		}
	}
}
