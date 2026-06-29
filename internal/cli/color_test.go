package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

var ansiPattern = regexp.MustCompile("\x1b\\[[0-9]+m")

func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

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

func TestSummaryKeepsColumnsAlignedWhenColored(t *testing.T) {
	// Statuses of differing visible widths, so the EXIT column only lines up if
	// padding is computed on the plain word rather than the colored byte length.
	results := []task.ProjectResult{okResult("api"), skippedResult("web-service"), failedResult("db")}

	var plain, colored bytes.Buffer
	if err := writeRunText(&plain, results, false); err != nil {
		t.Fatalf("writeRunText (plain): %v", err)
	}
	if err := writeRunText(&colored, results, true); err != nil {
		t.Fatalf("writeRunText (colored): %v", err)
	}

	if got := stripANSI(colored.String()); got != plain.String() {
		t.Errorf("coloring changed the layout\nplain:\n%q\ncolored, escapes stripped:\n%q", plain.String(), got)
	}
}

func TestJSONSummaryHasNoEscapesEvenWhenColored(t *testing.T) {
	var buf bytes.Buffer
	results := []task.ProjectResult{cachedResult("api"), failedResult("web")}

	// JSON is machine-facing, so color must never leak into it.
	if err := writeSummary(&buf, results, true, true); err != nil {
		t.Fatalf("writeSummary: %v", err)
	}

	if strings.Contains(buf.String(), "\x1b") {
		t.Errorf("JSON summary should never contain ANSI escapes\n%q", buf.String())
	}
}

func TestColorDisabledForNonTerminalWriter(t *testing.T) {
	regularFile, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	defer regularFile.Close()

	cases := map[string]io.Writer{
		"a buffer is not a terminal":       &bytes.Buffer{},
		"a regular file is not a terminal": regularFile,
	}
	for name, writer := range cases {
		if colorEnabled(writer, "") {
			t.Errorf("%s: colorEnabled = true, want false", name)
		}
	}
}

func TestColorDisabledWhenNoColorSet(t *testing.T) {
	// A character device would otherwise enable color, so this proves NO_COLOR
	// overrides the terminal check rather than just hitting the non-terminal path.
	device, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatalf("open %s: %v", os.DevNull, err)
	}
	defer device.Close()

	if colorEnabled(device, "1") {
		t.Error("colorEnabled = true with NO_COLOR set, want false")
	}
}

func TestColorEnabledForCharacterDevice(t *testing.T) {
	// /dev/null is a character device, the same file class as a terminal, so it
	// stands in for one without needing a pty.
	device, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatalf("open %s: %v", os.DevNull, err)
	}
	defer device.Close()

	if !colorEnabled(device, "") {
		t.Error("colorEnabled = false for a character device, want true")
	}
}
