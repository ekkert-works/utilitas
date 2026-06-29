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

// loggerOrDiscard returns logger, or a logger that discards everything when it
// is nil, so a handler can log unconditionally.
func loggerOrDiscard(logger *slog.Logger) *slog.Logger {
	if logger != nil {
		return logger
	}
	return slog.New(slog.NewTextHandler(io.Discard, nil))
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
