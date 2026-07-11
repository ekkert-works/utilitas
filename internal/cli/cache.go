package cli

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/usecases"
)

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
