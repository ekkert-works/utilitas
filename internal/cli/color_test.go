package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

const (
	red    = "\x1b[31m"
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	reset  = "\x1b[0m"
)

func cachedResult(name string) task.ProjectResult {
	return task.ProjectResult{Project: project.Project{Name: name}, Cached: true}
}

func okResult(name string) task.ProjectResult {
	return task.ProjectResult{Project: project.Project{Name: name}}
}

func TestSummaryPaintsGreenStatusesGreen(t *testing.T) {
	var buf bytes.Buffer
	results := []task.ProjectResult{cachedResult("api"), okResult("web")}

	if err := writeRunText(&buf, results, true); err != nil {
		t.Fatalf("writeRunText: %v", err)
	}

	out := buf.String()
	for status := range map[string]bool{"cached": true, "ok": true} {
		if !strings.Contains(out, green+status+reset) {
			t.Errorf("status %q should be wrapped in green\n%q", status, out)
		}
	}
}
