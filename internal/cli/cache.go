package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/usecases"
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

// RunCachePrune applies the workspace's cache limits through the pruner and writes
// a one-line summary of what it removed to out.
func RunCachePrune(logger *slog.Logger, fsys fs.FS, pruner usecases.CachePruner, out io.Writer) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	result, err := usecases.PruneCache(fsys, pruner)
	if err != nil {
		return err
	}
	logger.Info("pruned cache",
		"removed", result.Removed, "bytesFreed", result.BytesFreed,
		"durationMs", time.Since(start).Milliseconds())

	_, err = fmt.Fprintf(out, "pruned %d cache entries, freed %d bytes\n", result.Removed, result.BytesFreed)
	return err
}
