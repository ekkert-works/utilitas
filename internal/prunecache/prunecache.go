// Package prunecache bounds the on-disk task cache to the workspace's configured
// size and TTL limits.
package prunecache

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/project"
)

// CachePruneResult is the outcome of a cache prune: how many entries were removed
// and how many bytes they freed.
type CachePruneResult struct {
	Removed    int
	BytesFreed int64
}

// CachePruner applies the cache limits to the on-disk cache. It is the outbound
// port the CLI wires to the cache adapter; tests pass a fake.
type CachePruner struct {
	Prune func(limits project.CacheLimits) (CachePruneResult, error)
}

// PruneCache reads the workspace's cache limits and applies them through the
// pruner. With no limits configured there is nothing to enforce, so the pruner is
// not called and the cache is left untouched.
func PruneCache(fsys fs.FS, pruner CachePruner) (CachePruneResult, error) {
	limits, err := project.ReadCacheLimits(fsys)
	if err != nil {
		return CachePruneResult{}, err
	}
	if limits == (project.CacheLimits{}) {
		return CachePruneResult{}, nil
	}
	return pruner.Prune(limits)
}
