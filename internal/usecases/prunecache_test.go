package usecases_test

import (
	"testing"
	"testing/fstest"
	"time"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/usecases"
)

func TestPruneCacheForwardsConfiguredLimits(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("cache:\n  max_size: 2KiB\n  ttl: 48h\n")},
	}
	var got project.CacheLimits
	pruner := usecases.CachePruner{
		Prune: func(limits project.CacheLimits) (usecases.CachePruneResult, error) {
			got = limits
			return usecases.CachePruneResult{Removed: 3, BytesFreed: 4096}, nil
		},
	}

	result, err := usecases.PruneCache(fsys, pruner)
	if err != nil {
		t.Fatalf("PruneCache: %v", err)
	}

	if got.MaxSize != 2<<10 || got.TTL != 48*time.Hour {
		t.Errorf("pruner received limits %+v, want max_size 2KiB and ttl 48h", got)
	}
	want := usecases.CachePruneResult{Removed: 3, BytesFreed: 4096}
	if result != want {
		t.Errorf("result = %+v, want the pruner's result %+v passed through", result, want)
	}
}
