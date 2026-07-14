package project

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"time"
)

// CacheLimits bounds the on-disk cache, read from the root utilitas.yaml. A zero
// MaxSize disables size eviction and a zero TTL disables expiry. MaxSize is bytes.
type CacheLimits struct {
	MaxSize int64
	TTL     time.Duration
}

// cacheConfig is the raw "cache" block of a utilitas.yaml, before parsing. Sizes
// and durations are kept as strings so the reader owns their validation.
type cacheConfig struct {
	MaxSize string `yaml:"max_size"`
	TTL     string `yaml:"ttl"`
}

// ReadCacheLimits returns the cache limits declared under the "cache" key at the
// top level of the root utilitas.yaml. An absent file or field yields the zero
// limits without error. The file is decoded strictly, so an unknown key is a
// ConfigError; a malformed max_size or ttl is also a ConfigError.
func ReadCacheLimits(fsys fs.FS) (CacheLimits, error) {
	content, err := fs.ReadFile(fsys, configFile)
	if errors.Is(err, fs.ErrNotExist) {
		return CacheLimits{}, nil
	}
	if err != nil {
		return CacheLimits{}, err
	}
	cfg, err := decodeConfig(configFile, content)
	if err != nil {
		return CacheLimits{}, err
	}
	return parseCacheLimits(cfg.Cache)
}

// parseCacheLimits turns the raw cache block into validated limits, wrapping a
// malformed value in a ConfigError that names the offending field.
func parseCacheLimits(cfg cacheConfig) (CacheLimits, error) {
	maxSize, err := parseSize(cfg.MaxSize)
	if err != nil {
		return CacheLimits{}, &ConfigError{Path: configFile, Err: fmt.Errorf("cache max_size: %w", err)}
	}
	ttl, err := parseTTL(cfg.TTL)
	if err != nil {
		return CacheLimits{}, &ConfigError{Path: configFile, Err: fmt.Errorf("cache ttl: %w", err)}
	}
	return CacheLimits{MaxSize: maxSize, TTL: ttl}, nil
}

// byteUnits maps the accepted size suffixes to their multiplier. Both IEC
// (KiB, MiB, ...) and SI-style (KB, MB, ...) suffixes are binary multiples, so
// 1GB equals 1GiB. Longer suffixes come first so "GiB" and "GB" match before
// the bare "B".
var byteUnits = []struct {
	suffix     string
	multiplier int64
}{
	{"TiB", 1 << 40},
	{"GiB", 1 << 30},
	{"MiB", 1 << 20},
	{"KiB", 1 << 10},
	{"TB", 1 << 40},
	{"GB", 1 << 30},
	{"MB", 1 << 20},
	{"KB", 1 << 10},
	{"B", 1},
}

// parseSize parses a byte size such as "512MiB" or a bare byte count. An empty
// string is zero, meaning no size limit.
func parseSize(text string) (int64, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0, nil
	}
	number, multiplier := splitSize(trimmed)
	value, err := strconv.ParseInt(strings.TrimSpace(number), 10, 64)
	if err != nil || value < 0 {
		return 0, fmt.Errorf("invalid size %q", text)
	}
	return value * multiplier, nil
}

// splitSize separates a size into its numeric part and its unit multiplier. A
// string with no known suffix is a bare byte count.
func splitSize(text string) (number string, multiplier int64) {
	for _, unit := range byteUnits {
		if number, found := strings.CutSuffix(text, unit.suffix); found {
			return number, unit.multiplier
		}
	}
	return text, 1
}

// parseTTL parses a Go duration such as "720h". An empty string is zero, meaning
// no expiry.
func parseTTL(text string) (time.Duration, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0, nil
	}
	return time.ParseDuration(trimmed)
}
