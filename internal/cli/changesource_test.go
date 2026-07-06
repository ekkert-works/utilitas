package cli

import "testing"

func TestResolveChangeSourceDefaultsToBranch(t *testing.T) {
	source, err := resolveChangeSource(changeSourceFlags{})
	if err != nil {
		t.Fatalf("resolveChangeSource: %v", err)
	}
	if source != sourceBranch {
		t.Errorf("resolveChangeSource = %v, want sourceBranch", source)
	}
}
