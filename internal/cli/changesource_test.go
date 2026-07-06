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
			if _, err := resolveChangeSource(c.flags); err == nil {
				t.Errorf("resolveChangeSource(%s) = nil error, want an error", c.name)
			}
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
		{"files with since", changeSourceFlags{files: []string{"a.go"}, since: "HEAD~1"}, true},
		{"files with to", changeSourceFlags{files: []string{"a.go"}, to: "HEAD"}, true},
		{"staged with base", changeSourceFlags{staged: true, base: "develop"}, true},
		{"staged with to", changeSourceFlags{staged: true, to: "HEAD"}, true},
		{"uncommitted with since", changeSourceFlags{uncommitted: true, since: "HEAD~1"}, true},
		{"committed with to", changeSourceFlags{committed: true, to: "HEAD"}, true},
		{"committed with base", changeSourceFlags{committed: true, base: "develop"}, false},
		{"committed with since", changeSourceFlags{committed: true, since: "HEAD~3"}, false},
		{"branch with base and to", changeSourceFlags{base: "develop", to: "HEAD"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := resolveChangeSource(c.flags)
			if c.wantErr && err == nil {
				t.Errorf("resolveChangeSource(%s) = nil error, want an error", c.name)
			}
			if !c.wantErr && err != nil {
				t.Errorf("resolveChangeSource(%s) = %v, want no error", c.name, err)
			}
		})
	}
}
