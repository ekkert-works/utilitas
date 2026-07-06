package cli_test

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestRunValidateReportsSuccessForValidWorkspace(t *testing.T) {
	fsys := fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\n")},
	}
	var out bytes.Buffer

	if err := cli.RunValidate(nil, fsys, &out); err != nil {
		t.Fatalf("RunValidate() = %v, want success", err)
	}

	if !strings.Contains(out.String(), "1") || !strings.Contains(strings.ToLower(out.String()), "valid") {
		t.Errorf("RunValidate output = %q, want it to report 1 valid project", out.String())
	}
}
