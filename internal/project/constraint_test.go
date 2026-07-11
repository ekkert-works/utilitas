package project_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.NoError(t, err)
	require.Len(t, rules, 1)
	rule := rules[0]
	assert.Equal(t, "libs/**", rule.Source)
	assert.Equal(t, []string{"libs/**"}, rule.Allow)
	assert.Equal(t, []string{"apps/**"}, rule.Deny)
}

func TestReadDependencyConstraintsDefaultsToNone(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"no config file":         {},
		"config without the key": {"utilitas.yaml": &fstest.MapFile{Data: []byte("name: root\n")}},
	}
	for name, fsys := range cases {
		t.Run(name, func(t *testing.T) {
			rules, err := project.ReadDependencyConstraints(fsys)
			require.NoError(t, err)
			assert.Empty(t, rules, "want no rules")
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
	require.Error(t, err, "constraints outside the root should be a ConfigError")

	var configErr *project.ConfigError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "services/api/utilitas.yaml", configErr.Path)
	assert.ErrorContains(t, err, "dependency_constraints", "error should explain dependency_constraints is root-only")
	assert.ErrorContains(t, err, "root", "error should explain dependency_constraints is root-only")
}

func TestReadDependencyConstraintsRejectsEmptySource(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n  - deny: [\"apps/**\"]\n")},
	}

	_, err := project.ReadDependencyConstraints(fsys)
	require.Error(t, err, "an empty source should be a ConfigError")

	var configErr *project.ConfigError
	require.ErrorAs(t, err, &configErr)
	assert.ErrorContains(t, err, "source", "error should name the missing source")
}

func TestReadDependencyConstraintsRejectsRuleWithoutAllowOrDeny(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n  - source: \"libs/**\"\n")},
	}

	_, err := project.ReadDependencyConstraints(fsys)
	require.Error(t, err, "a rule with neither allow nor deny should be a ConfigError")

	var configErr *project.ConfigError
	require.ErrorAs(t, err, &configErr)
	assert.ErrorContains(t, err, "allow", "error should mention allow or deny")
	assert.ErrorContains(t, err, "deny", "error should mention allow or deny")
}
