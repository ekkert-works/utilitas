package cli_test

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/usecases"
)

func TestRunCachePruneReportsWhatWasPruned(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("cache:\n  max_size: 1KiB\n")},
	}
	pruner := usecases.CachePruner{
		Prune: func(project.CacheLimits) (usecases.CachePruneResult, error) {
			return usecases.CachePruneResult{Removed: 3, BytesFreed: 4096}, nil
		},
	}
	var out bytes.Buffer

	if err := cli.RunCachePrune(nil, fsys, pruner, &out); err != nil {
		t.Fatalf("RunCachePrune: %v", err)
	}

	if !strings.Contains(out.String(), "3") || !strings.Contains(out.String(), "4096") {
		t.Errorf("output = %q, want it to report 3 entries removed and 4096 bytes freed", out.String())
	}
}

func TestStartCacheCleanupPrunesWithConfiguredLimits(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("cache:\n  max_size: 2KiB\n  ttl: 48h\n")},
	}
	pruned := make(chan project.CacheLimits, 1)
	pruner := usecases.CachePruner{
		Prune: func(limits project.CacheLimits) (usecases.CachePruneResult, error) {
			pruned <- limits
			return usecases.CachePruneResult{Removed: 1, BytesFreed: 10}, nil
		},
	}

	join := cli.StartCacheCleanup(nil, fsys, pruner)
	join()

	select {
	case got := <-pruned:
		if got.MaxSize != 2<<10 || got.TTL != 48*time.Hour {
			t.Errorf("pruner limits = %+v, want max_size 2KiB and ttl 48h", got)
		}
	default:
		t.Error("join returned before the pruner ran; cleanup was not joined")
	}
}

func TestStartCacheCleanupSwallowsPruneErrors(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("cache:\n  ttl: 1h\n")},
	}
	pruner := usecases.CachePruner{
		Prune: func(project.CacheLimits) (usecases.CachePruneResult, error) {
			return usecases.CachePruneResult{}, errors.New("disk gone")
		},
	}
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))

	// StartCacheCleanup hands back only a join function, no error, so a prune
	// failure cannot fail the run. The error is logged and join returns normally.
	join := cli.StartCacheCleanup(logger, fsys, pruner)
	join()

	if !strings.Contains(logs.String(), "disk gone") {
		t.Errorf("logs = %q, want the prune error logged", logs.String())
	}
}

func TestCachePruneCommandPrunesTheCache(t *testing.T) {
	dir := t.TempDir()
	writeRepoFile(t, dir, "utilitas.yaml", "cache:\n  ttl: 1h\n")
	writeRepoFile(t, dir, ".utilitas/cache/stale.json", `{"ExitCode":0,"Output":"old"}`)
	writeRepoFile(t, dir, ".utilitas/cache/fresh.json", `{"ExitCode":0,"Output":"new"}`)

	stalePath := filepath.Join(dir, ".utilitas", "cache", "stale.json")
	freshPath := filepath.Join(dir, ".utilitas", "cache", "fresh.json")
	old := time.Now().Add(-1000 * time.Hour)
	if err := os.Chtimes(stalePath, old, old); err != nil {
		t.Fatalf("Chtimes: %v", err)
	}

	cmd := cli.NewRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"cache", "prune", "--root", dir})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("cache prune: %v\nstderr:\n%s", err, stderr.String())
	}

	if _, err := os.Stat(stalePath); !os.IsNotExist(err) {
		t.Errorf("stale entry still present after prune (stat err = %v)", err)
	}
	if _, err := os.Stat(freshPath); err != nil {
		t.Errorf("fresh entry was removed by prune: %v", err)
	}
	if !strings.Contains(stdout.String(), "1") {
		t.Errorf("output = %q, want it to report 1 entry pruned", stdout.String())
	}
}
