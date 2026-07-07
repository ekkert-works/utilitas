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
