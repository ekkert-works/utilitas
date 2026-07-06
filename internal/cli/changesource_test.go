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
			if err != nil {
				t.Fatalf("resolveChangeSource: %v", err)
			}
			if got != c.want {
				t.Errorf("resolveChangeSource = %v, want %v", got, c.want)
			}
		})
	}
}
