package shell_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/adapters/shell"
)

func TestRunStreamedWritesToOutWhileCapturing(t *testing.T) {
	var live bytes.Buffer
	res, err := shell.Runner{}.RunStreamed(context.Background(), t.TempDir(), "echo streamed", &live)
	require.NoError(t, err)
	assert.Contains(t, live.String(), "streamed", "live writer should receive the output as produced")
	assert.Contains(t, res.Output, "streamed", "captured output should also contain the output")
}

func TestRunCapturesOutputAndZeroExit(t *testing.T) {
	res, err := shell.Runner{}.Run(context.Background(), t.TempDir(), "echo hello")
	require.NoError(t, err)
	assert.Equal(t, 0, res.ExitCode)
	assert.Contains(t, res.Output, "hello")
}

func TestRunCapturesNonZeroExit(t *testing.T) {
	res, err := shell.Runner{}.Run(context.Background(), t.TempDir(), "exit 3")
	require.NoError(t, err)
	assert.Equal(t, 3, res.ExitCode)
}

func TestRunStopsWhenContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := shell.Runner{}.Run(ctx, t.TempDir(), "echo should-not-run")
	require.ErrorIs(t, err, context.Canceled)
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
		require.Fail(t, "Run did not return after the running command was canceled")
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
	require.Fail(t, "command did not start in time")
}
