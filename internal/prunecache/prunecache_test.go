package prunecache_test

import (
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/prunecache"
)

func TestPruneCacheForwardsConfiguredLimits(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("cache:\n  max_size: 2KiB\n  ttl: 48h\n")},
	}
	var got project.CacheLimits
	pruner := prunecache.CachePruner{
		Prune: func(limits project.CacheLimits) (prunecache.CachePruneResult, error) {
			got = limits
			return prunecache.CachePruneResult{Removed: 3, BytesFreed: 4096}, nil
		},
	}

	result, err := prunecache.PruneCache(fsys, pruner)
	require.NoError(t, err)

	assert.Equal(t, int64(2<<10), got.MaxSize, "pruner should receive max_size 2KiB")
	assert.Equal(t, 48*time.Hour, got.TTL, "pruner should receive ttl 48h")
	want := prunecache.CachePruneResult{Removed: 3, BytesFreed: 4096}
	assert.Equal(t, want, result, "result should pass through the pruner's result")
}

func TestPruneCacheSkipsThePrunerWhenNoLimitsConfigured(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("global_dependencies:\n  - Dockerfile\n")},
	}
	called := false
	pruner := prunecache.CachePruner{
		Prune: func(project.CacheLimits) (prunecache.CachePruneResult, error) {
			called = true
			return prunecache.CachePruneResult{}, nil
		},
	}

	result, err := prunecache.PruneCache(fsys, pruner)
	require.NoError(t, err)

	assert.False(t, called, "pruner should be skipped when no cache limits are configured")
	assert.Equal(t, prunecache.CachePruneResult{}, result, "result should be the zero result when nothing is configured")
}
