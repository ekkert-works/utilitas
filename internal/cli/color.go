package cli

const (
	ansiReset  = "\x1b[0m"
	ansiRed    = "\x1b[31m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
)

// statusColor maps a status word to its ANSI color: failures red, successes
// green, neutral outcomes yellow. An unknown status gets no color.
func statusColor(status string) string {
	switch status {
	case "error", "failed":
		return ansiRed
	case "cached", "ok":
		return ansiGreen
	case "n/a", "skipped":
		return ansiYellow
	default:
		return ""
	}
}

// paint wraps text in an ANSI color, leaving it untouched when color is empty.
func paint(text, color string) string {
	if color == "" {
		return text
	}
	return color + text + ansiReset
}
