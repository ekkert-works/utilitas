package cli

import (
	"bytes"
	"errors"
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

func erroredResult(name string) task.ProjectResult {
	return task.ProjectResult{Project: project.Project{Name: name}, Err: errors.New("boom")}
}

func failedResult(name string) task.ProjectResult {
	return task.ProjectResult{Project: project.Project{Name: name}, Result: task.Result{ExitCode: 1}}
}

func notApplicableResult(name string) task.ProjectResult {
	return task.ProjectResult{Project: project.Project{Name: name}, NoTask: true}
}

func skippedResult(name string) task.ProjectResult {
	return task.ProjectResult{Project: project.Project{Name: name}, Skipped: true}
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

func TestSummaryPaintsRedStatusesRed(t *testing.T) {
	var buf bytes.Buffer
	results := []task.ProjectResult{erroredResult("api"), failedResult("web")}

	if err := writeRunText(&buf, results, true); err != nil {
		t.Fatalf("writeRunText: %v", err)
	}

	out := buf.String()
	for status := range map[string]bool{"error": true, "failed": true} {
		if !strings.Contains(out, red+status+reset) {
			t.Errorf("status %q should be wrapped in red\n%q", status, out)
		}
	}
}

func TestSummaryPaintsYellowStatusesYellow(t *testing.T) {
	var buf bytes.Buffer
	results := []task.ProjectResult{notApplicableResult("api"), skippedResult("web")}

	if err := writeRunText(&buf, results, true); err != nil {
		t.Fatalf("writeRunText: %v", err)
	}

	out := buf.String()
	for status := range map[string]bool{"n/a": true, "skipped": true} {
		if !strings.Contains(out, yellow+status+reset) {
			t.Errorf("status %q should be wrapped in yellow\n%q", status, out)
		}
	}
}

func TestSummaryEmitsNoEscapesWhenColorDisabled(t *testing.T) {
	var buf bytes.Buffer
	results := []task.ProjectResult{cachedResult("api"), failedResult("web"), skippedResult("db")}

	if err := writeRunText(&buf, results, false); err != nil {
		t.Fatalf("writeRunText: %v", err)
	}

	if strings.Contains(buf.String(), "\x1b") {
		t.Errorf("color disabled should emit no ANSI escapes\n%q", buf.String())
	}
}
