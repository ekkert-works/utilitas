package cli_test

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/prunecache"
)

func TestRunCachePruneReportsWhatWasPruned(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("cache:\n  max_size: 1KiB\n")},
	}
	pruner := prunecache.CachePruner{
		Prune: func(project.CacheLimits) (prunecache.CachePruneResult, error) {
			return prunecache.CachePruneResult{Removed: 3, BytesFreed: 4096}, nil
		},
	}
	var out bytes.Buffer

	require.NoError(t, cli.RunCachePrune(nil, fsys, pruner, &out))

	assert.Contains(t, out.String(), "3", "output should report 3 entries removed")
	assert.Contains(t, out.String(), "4096", "output should report 4096 bytes freed")
}

func TestStartCacheCleanupPrunesWithConfiguredLimits(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("cache:\n  max_size: 2KiB\n  ttl: 48h\n")},
	}
	pruned := make(chan project.CacheLimits, 1)
	pruner := prunecache.CachePruner{
		Prune: func(limits project.CacheLimits) (prunecache.CachePruneResult, error) {
			pruned <- limits
			return prunecache.CachePruneResult{Removed: 1, BytesFreed: 10}, nil
		},
	}

	join := cli.StartCacheCleanup(nil, fsys, pruner)
	join()

	select {
	case got := <-pruned:
		assert.Equal(t, int64(2<<10), got.MaxSize, "pruner should receive max_size 2KiB")
		assert.Equal(t, 48*time.Hour, got.TTL, "pruner should receive ttl 48h")
	default:
		require.Fail(t, "join returned before the pruner ran; cleanup was not joined")
	}
}

func TestStartCacheCleanupSwallowsPruneErrors(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("cache:\n  ttl: 1h\n")},
	}
	pruner := prunecache.CachePruner{
		Prune: func(project.CacheLimits) (prunecache.CachePruneResult, error) {
			return prunecache.CachePruneResult{}, errors.New("disk gone")
		},
	}
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))

	// StartCacheCleanup hands back only a join function, no error, so a prune
	// failure cannot fail the run. The error is logged and join returns normally.
	join := cli.StartCacheCleanup(logger, fsys, pruner)
	join()

	assert.Contains(t, logs.String(), "disk gone", "logs should carry the prune error")
}

func TestCachePruneCommandPrunesTheCache(t *testing.T) {
	dir := t.TempDir()
	writeRepoFile(t, dir, "utilitas.yaml", "cache:\n  ttl: 1h\n")
	writeRepoFile(t, dir, ".utilitas/cache/stale.json", `{"ExitCode":0,"Output":"old"}`)
	writeRepoFile(t, dir, ".utilitas/cache/fresh.json", `{"ExitCode":0,"Output":"new"}`)

	stalePath := filepath.Join(dir, ".utilitas", "cache", "stale.json")
	freshPath := filepath.Join(dir, ".utilitas", "cache", "fresh.json")
	old := time.Now().Add(-1000 * time.Hour)
	require.NoError(t, os.Chtimes(stalePath, old, old))

	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"cache", "prune", "--root", dir})
	require.NoErrorf(t, cmd.Execute(), "cache prune\nstderr:\n%s", stderr.String())

	assert.NoFileExists(t, stalePath, "stale entry should be pruned")
	assert.FileExists(t, freshPath, "fresh entry should survive prune")
	assert.Contains(t, stdout.String(), "1", "output should report 1 entry pruned")
}
