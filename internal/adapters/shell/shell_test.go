package shell_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ekkert/utilitas/internal/adapters/shell"
)

func TestRunStreamedWritesToOutWhileCapturing(t *testing.T) {
	var live bytes.Buffer
	res, err := shell.Runner{}.RunStreamed(context.Background(), t.TempDir(), "echo streamed", &live)
	if err != nil {
		t.Fatalf("RunStreamed: %v", err)
	}
	if !strings.Contains(live.String(), "streamed") {
		t.Errorf("live writer = %q, want it to receive the output as produced", live.String())
	}
	if !strings.Contains(res.Output, "streamed") {
		t.Errorf("captured output = %q, want it to also contain the output", res.Output)
	}
}

func TestRunCapturesOutputAndZeroExit(t *testing.T) {
	res, err := shell.Runner{}.Run(context.Background(), t.TempDir(), "echo hello")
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
	res, err := shell.Runner{}.Run(context.Background(), t.TempDir(), "exit 3")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.ExitCode != 3 {
		t.Errorf("exit code = %d, want 3", res.ExitCode)
	}
}

func TestRunStopsWhenContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := shell.Runner{}.Run(ctx, t.TempDir(), "echo should-not-run")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestRunCancelTerminatesRunningCommand(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		// sh forks sleep as a child, so cancellation must kill the whole
		// process group, not just sh, or the orphaned sleep holds the pipe open.
		// sleep is started before the marker so it is already running, and in the
		// group, by the time the test cancels.
		shell.Runner{}.Run(ctx, dir, "sleep 30 & touch started; wait")
		close(done)
	}()

	awaitFile(t, filepath.Join(dir, "started"))
	cancel()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after the running command was canceled")
	}
}

func awaitFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("command did not start in time")
}
