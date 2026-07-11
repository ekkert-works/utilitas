package usecases_test

import (
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.NoError(t, err)

	assert.Equal(t, int64(2<<10), got.MaxSize, "pruner should receive max_size 2KiB")
	assert.Equal(t, 48*time.Hour, got.TTL, "pruner should receive ttl 48h")
	want := usecases.CachePruneResult{Removed: 3, BytesFreed: 4096}
	assert.Equal(t, want, result, "result should pass through the pruner's result")
}

func TestPruneCacheSkipsThePrunerWhenNoLimitsConfigured(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("global_dependencies:\n  - Dockerfile\n")},
	}
	called := false
	pruner := usecases.CachePruner{
		Prune: func(project.CacheLimits) (usecases.CachePruneResult, error) {
			called = true
			return usecases.CachePruneResult{}, nil
		},
	}

	result, err := usecases.PruneCache(fsys, pruner)
	require.NoError(t, err)

	assert.False(t, called, "pruner should be skipped when no cache limits are configured")
	assert.Equal(t, usecases.CachePruneResult{}, result, "result should be the zero result when nothing is configured")
}
