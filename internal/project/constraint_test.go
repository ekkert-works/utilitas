package project_test

import (
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/project"
)

func TestReadDependencyConstraintsReadsRules(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n" +
				"  - source: \"libs/**\"\n" +
				"    allow: [\"libs/**\"]\n" +
				"    deny: [\"apps/**\"]\n")},
	}

	rules, err := project.ReadDependencyConstraints(fsys)
	if err != nil {
		t.Fatalf("ReadDependencyConstraints: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("got %d rules, want 1", len(rules))
	}
	rule := rules[0]
	if rule.Source != "libs/**" {
		t.Errorf("Source = %q, want libs/**", rule.Source)
	}
	if len(rule.Allow) != 1 || rule.Allow[0] != "libs/**" {
		t.Errorf("Allow = %v, want [libs/**]", rule.Allow)
	}
	if len(rule.Deny) != 1 || rule.Deny[0] != "apps/**" {
		t.Errorf("Deny = %v, want [apps/**]", rule.Deny)
	}
}

func TestReadDependencyConstraintsDefaultsToNone(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"no config file":          {},
		"config without the key":  {"utilitas.yaml": &fstest.MapFile{Data: []byte("name: root\n")}},
	}
	for name, fsys := range cases {
		t.Run(name, func(t *testing.T) {
			rules, err := project.ReadDependencyConstraints(fsys)
			if err != nil {
				t.Fatalf("ReadDependencyConstraints: %v", err)
			}
			if len(rules) != 0 {
				t.Errorf("got %d rules, want none", len(rules))
			}
		})
	}
}
