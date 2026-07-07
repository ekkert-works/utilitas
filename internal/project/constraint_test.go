package project_test

import (
	"errors"
	"strings"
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

func TestDependencyConstraintsInNonRootConfigIsRejected(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod": &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"services/api/utilitas.yaml": &fstest.MapFile{Data: []byte(
			"name: api\ndependency_constraints:\n  - source: \"libs/**\"\n    deny: [\"apps/**\"]\n")},
	}

	_, err := project.Discover(fsys)
	if err == nil {
		t.Fatal("Discover() = nil error, want a ConfigError for constraints outside the root")
	}

	var configErr *project.ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("Discover() error = %v, want a *project.ConfigError", err)
	}
	if configErr.Path != "services/api/utilitas.yaml" {
		t.Errorf("ConfigError.Path = %q, want the config file path", configErr.Path)
	}
	if !strings.Contains(err.Error(), "dependency_constraints") || !strings.Contains(err.Error(), "root") {
		t.Errorf("error %q should explain dependency_constraints is root-only", err)
	}
}

func TestReadDependencyConstraintsRejectsEmptySource(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n  - deny: [\"apps/**\"]\n")},
	}

	_, err := project.ReadDependencyConstraints(fsys)
	if err == nil {
		t.Fatal("ReadDependencyConstraints() = nil error, want a ConfigError for an empty source")
	}

	var configErr *project.ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("error = %v, want a *project.ConfigError", err)
	}
	if !strings.Contains(err.Error(), "source") {
		t.Errorf("error %q should name the missing source", err)
	}
}

func TestReadDependencyConstraintsRejectsRuleWithoutAllowOrDeny(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n  - source: \"libs/**\"\n")},
	}

	_, err := project.ReadDependencyConstraints(fsys)
	if err == nil {
		t.Fatal("ReadDependencyConstraints() = nil error, want a ConfigError for a rule with neither allow nor deny")
	}

	var configErr *project.ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("error = %v, want a *project.ConfigError", err)
	}
	if !strings.Contains(err.Error(), "allow") || !strings.Contains(err.Error(), "deny") {
		t.Errorf("error %q should mention allow or deny", err)
	}
}
