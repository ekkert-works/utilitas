package cli

import (
	"io"
	"log/slog"
	"strings"
)

// newLogger builds a text logger that writes to out at the given level. An
// unrecognized level falls back to info.
func newLogger(out io.Writer, level string) *slog.Logger {
	return slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: parseLevel(level)}))
}

// parseLevel maps a level name to its slog.Level, defaulting to info.
func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
