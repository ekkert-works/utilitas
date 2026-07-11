package cli_test

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"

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
