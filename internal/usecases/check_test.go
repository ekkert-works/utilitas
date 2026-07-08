package usecases_test

import (
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/usecases"
)

// TestCheckReturnsCyclesAndConstraintViolations checks that Check reports both a
// dependency cycle (web <-> api) and a constraint violation (auth -> web breaks
// the libs -> apps deny rule) over the same workspace.
func TestCheckReturnsCyclesAndConstraintViolations(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte(
			"dependency_constraints:\n  - source: \"libs/**\"\n    deny: [\"apps/**\"]\n")},
		"libs/auth/go.mod":        &fstest.MapFile{Data: []byte("module example.com/auth\n")},
		"libs/auth/utilitas.yaml": &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/web\n")},
		"apps/web/go.mod":         &fstest.MapFile{Data: []byte("module example.com/web\n")},
		"apps/web/utilitas.yaml":  &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/api\n")},
		"apps/api/go.mod":         &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"apps/api/utilitas.yaml":  &fstest.MapFile{Data: []byte("depends_on:\n  - example.com/web\n")},
	}

	result, err := usecases.Check(fsys)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(result.Cycles) == 0 {
		t.Errorf("Cycles = %v, want at least one cycle", result.Cycles)
	}
	if len(result.Violations) == 0 {
		t.Errorf("Violations = %v, want the libs -> apps violation", result.Violations)
	}
}
