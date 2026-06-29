package shell_test

import (
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/adapters/shell"
)

func TestRunCapturesOutputAndZeroExit(t *testing.T) {
	res, err := shell.Runner{}.Run(t.TempDir(), "echo hello")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.ExitCode != 0 {
		t.Errorf("exit code = %d, want 0", res.ExitCode)
	}
	if !strings.Contains(res.Output, "hello") {
		t.Errorf("output %q should contain hello", res.Output)
	}
}

func TestRunCapturesNonZeroExit(t *testing.T) {
	res, err := shell.Runner{}.Run(t.TempDir(), "exit 3")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.ExitCode != 3 {
		t.Errorf("exit code = %d, want 3", res.ExitCode)
	}
}
