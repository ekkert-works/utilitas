package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

	require.NoError(t, writeRunText(&buf, results, true))

	out := buf.String()
	for status := range map[string]bool{"cached": true, "ok": true} {
		assert.Containsf(t, out, green+status+reset, "status %q should be wrapped in green", status)
	}
}

func TestSummaryPaintsRedStatusesRed(t *testing.T) {
	var buf bytes.Buffer
	results := []task.ProjectResult{erroredResult("api"), failedResult("web")}

	require.NoError(t, writeRunText(&buf, results, true))

	out := buf.String()
	for status := range map[string]bool{"error": true, "failed": true} {
		assert.Containsf(t, out, red+status+reset, "status %q should be wrapped in red", status)
	}
}

func TestSummaryPaintsYellowStatusesYellow(t *testing.T) {
	var buf bytes.Buffer
	results := []task.ProjectResult{notApplicableResult("api"), skippedResult("web")}

	require.NoError(t, writeRunText(&buf, results, true))

	out := buf.String()
	for status := range map[string]bool{"n/a": true, "skipped": true} {
		assert.Containsf(t, out, yellow+status+reset, "status %q should be wrapped in yellow", status)
	}
}

func TestSummaryEmitsNoEscapesWhenColorDisabled(t *testing.T) {
	var buf bytes.Buffer
	results := []task.ProjectResult{cachedResult("api"), failedResult("web"), skippedResult("db")}

	require.NoError(t, writeRunText(&buf, results, false))

	assert.NotContains(t, buf.String(), "\x1b", "color disabled should emit no ANSI escapes")
}

func TestSummaryKeepsColumnsAlignedWhenColored(t *testing.T) {
	// Statuses of differing visible widths, so the EXIT column only lines up if
	// padding is computed on the plain word rather than the colored byte length.
	results := []task.ProjectResult{okResult("api"), skippedResult("web-service"), failedResult("db")}

	var plain, colored bytes.Buffer
	require.NoError(t, writeRunText(&plain, results, false), "writeRunText (plain)")
	require.NoError(t, writeRunText(&colored, results, true), "writeRunText (colored)")

	assert.Equal(t, plain.String(), stripANSI(colored.String()), "coloring changed the layout")
}

func TestJSONSummaryHasNoEscapesEvenWhenColored(t *testing.T) {
	var buf bytes.Buffer
	results := []task.ProjectResult{cachedResult("api"), failedResult("web")}

	// JSON is machine-facing, so color must never leak into it.
	require.NoError(t, writeSummary(&buf, results, true, true))

	assert.NotContains(t, buf.String(), "\x1b", "JSON summary should never contain ANSI escapes")
}

func TestColorDisabledForNonTerminalWriter(t *testing.T) {
	regularFile, err := os.Create(filepath.Join(t.TempDir(), "out"))
	require.NoError(t, err, "create temp file")
	defer regularFile.Close()

	cases := map[string]io.Writer{
		"a buffer is not a terminal":       &bytes.Buffer{},
		"a regular file is not a terminal": regularFile,
	}
	for name, writer := range cases {
		assert.Falsef(t, colorEnabled(writer, ""), "%s: colorEnabled should be false", name)
	}
}

func TestColorDisabledWhenNoColorSet(t *testing.T) {
	// A character device would otherwise enable color, so this proves NO_COLOR
	// overrides the terminal check rather than just hitting the non-terminal path.
	device, err := os.Open(os.DevNull)
	require.NoErrorf(t, err, "open %s", os.DevNull)
	defer device.Close()

	assert.False(t, colorEnabled(device, "1"), "colorEnabled should be false with NO_COLOR set")
}

func TestColorEnabledForCharacterDevice(t *testing.T) {
	// /dev/null is a character device, the same file class as a terminal, so it
	// stands in for one without needing a pty.
	device, err := os.Open(os.DevNull)
	require.NoErrorf(t, err, "open %s", os.DevNull)
	defer device.Close()

	assert.True(t, colorEnabled(device, ""), "colorEnabled should be true for a character device")
}
