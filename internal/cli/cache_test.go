package cli_test

import (
	"bytes"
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
