package cli_test

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestRunCheckReportsSuccessWhenRulesSatisfied(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n  - source: \"libs/**\"\n    deny: [\"apps/**\"]\n")},
		"libs/auth/go.mod":        &fstest.MapFile{Data: []byte("module example.com/auth\n")},
		"libs/auth/utilitas.yaml": &fstest.MapFile{Data: []byte("name: auth\n")},
	}
	var out bytes.Buffer

	if err := cli.RunCheck(nil, fsys, &out); err != nil {
		t.Fatalf("RunCheck() = %v, want success", err)
	}
	if !strings.Contains(strings.ToLower(out.String()), "no constraint violations") {
		t.Errorf("RunCheck output = %q, want a success message", out.String())
	}
}

func TestRunCheckListsViolationsAndFails(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n  - source: \"libs/**\"\n    deny: [\"apps/**\"]\n")},
		"libs/auth/go.mod":        &fstest.MapFile{Data: []byte("module example.com/auth\n")},
		"libs/auth/utilitas.yaml": &fstest.MapFile{Data: []byte("name: auth\ndepends_on:\n  - web\n")},
		"apps/web/go.mod":         &fstest.MapFile{Data: []byte("module example.com/web\n")},
		"apps/web/utilitas.yaml":  &fstest.MapFile{Data: []byte("name: web\n")},
	}
	var out bytes.Buffer

	err := cli.RunCheck(nil, fsys, &out)
	if err == nil {
		t.Fatal("RunCheck() = nil error, want a non-nil error for a broken rule")
	}
	if !strings.Contains(out.String(), "auth") || !strings.Contains(out.String(), "web") {
		t.Errorf("RunCheck output = %q, want it to name the violating projects", out.String())
	}
}
