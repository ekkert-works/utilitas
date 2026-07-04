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
