package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/prunecache"
	"github.com/spf13/cobra"
)

func init() { register(newCacheCommand) }

// newCacheCommand builds the "cache" command group. It has no action of its own;
// its subcommands operate on the on-disk task cache.
func newCacheCommand(a *app) *cobra.Command {
	cacheCmd := &cobra.Command{
		Use:   "cache",
		Short: "Manage the on-disk task cache",
	}
	cacheCmd.AddCommand(newCachePruneCommand(a))
	return cacheCmd
}

// newCachePruneCommand builds "cache prune", which evicts entries past the size
// and TTL limits configured in the root utilitas.yaml.
func newCachePruneCommand(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "prune",
		Short: "Evict cache entries past the configured size and TTL limits",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunCachePrune(a.logger(cmd.ErrOrStderr()), a.workspace(), a.cachePruner(), cmd.OutOrStdout())
		},
	}
}

// StartCacheCleanup launches a best-effort cache prune to run alongside a task
// run. The prune starts immediately and runs while the tasks execute; the returned
// join function waits for it, so callers join after the run's output is written and
// the user never waits on cleanup. A prune error is logged, never returned, so
// cleanup cannot fail the run. With no cache limits configured the prune is a no-op.
func StartCacheCleanup(logger *slog.Logger, fsys fs.FS, pruner prunecache.CachePruner) func() {
	logger = loggerOrDiscard(logger)
	done := make(chan struct{})
	go func() {
		defer close(done)
		result, err := prunecache.PruneCache(fsys, pruner)
		if err != nil {
			logger.Warn("cache cleanup failed", "err", err)
			return
		}
		if result.Removed > 0 {
			logger.Info("cache cleaned", "removed", result.Removed, "bytesFreed", result.BytesFreed)
		}
	}()
	return func() { <-done }
}

// RunCachePrune applies the workspace's cache limits through the pruner and writes
// a one-line summary of what it removed to out.
func RunCachePrune(logger *slog.Logger, fsys fs.FS, pruner prunecache.CachePruner, out io.Writer) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	result, err := prunecache.PruneCache(fsys, pruner)
	if err != nil {
		return err
	}
	logger.Info("pruned cache",
		"removed", result.Removed, "bytesFreed", result.BytesFreed,
		"durationMs", time.Since(start).Milliseconds())

	_, err = fmt.Fprintf(out, "pruned %d cache entries, freed %d bytes\n", result.Removed, result.BytesFreed)
	return err
}
