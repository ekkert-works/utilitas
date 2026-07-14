package project_test

import (
	"fmt"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/project"
)

func TestReadCacheLimitsParsesMaxSizeAndTTL(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("cache:\n  max_size: 1GiB\n  ttl: 720h\n")},
	}

	limits, err := project.ReadCacheLimits(fsys)
	require.NoError(t, err)

	assert.Equal(t, int64(1<<30), limits.MaxSize)
	assert.Equal(t, 720*time.Hour, limits.TTL)
}

func TestReadCacheLimitsRejectsMalformedValues(t *testing.T) {
	cases := []struct {
		name      string
		yaml      string
		wantField string
	}{
		{"non-numeric size", "cache:\n  max_size: banana\n", "max_size"},
		{"unsupported size unit", "cache:\n  max_size: 1PB\n", "max_size"},
		{"bad duration", "cache:\n  ttl: soon\n", "ttl"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fsys := fstest.MapFS{"utilitas.yaml": &fstest.MapFile{Data: []byte(c.yaml)}}

			_, err := project.ReadCacheLimits(fsys)
			require.Errorf(t, err, "ReadCacheLimits(%q) should be a ConfigError", c.yaml)
			var configErr *project.ConfigError
			require.ErrorAs(t, err, &configErr)
			assert.ErrorContainsf(t, err, c.wantField, "error should name the %q field", c.wantField)
		})
	}
}

func TestReadCacheLimitsDefaultsToZeroWhenAbsent(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"no config file": {},
		"config without a cache key": {
			"utilitas.yaml": &fstest.MapFile{Data: []byte("global_dependencies:\n  - Dockerfile\n")},
		},
	}
	for name, fsys := range cases {
		t.Run(name, func(t *testing.T) {
			limits, err := project.ReadCacheLimits(fsys)
			require.NoError(t, err)
			assert.Equal(t, project.CacheLimits{}, limits, "want the zero value (no limits)")
		})
	}
}

func TestReadCacheLimitsParsesTheSizeUnits(t *testing.T) {
	cases := []struct {
		size string
		want int64
	}{
		{"4096", 4096},
		{"512B", 512},
		{"2KiB", 2 << 10},
		{"3MiB", 3 << 20},
		{"1GiB", 1 << 30},
		{"1TiB", 1 << 40},
		{"512KB", 512 << 10},
		{"5MB", 5 << 20},
		{"2GB", 2 << 30},
		{"1TB", 1 << 40},
	}
	for _, c := range cases {
		t.Run(c.size, func(t *testing.T) {
			fsys := fstest.MapFS{
				"utilitas.yaml": &fstest.MapFile{Data: fmt.Appendf(nil, "cache:\n  max_size: %s\n", c.size)},
			}
			limits, err := project.ReadCacheLimits(fsys)
			require.NoError(t, err)
			assert.Equalf(t, c.want, limits.MaxSize, "MaxSize for %q", c.size)
		})
	}
}
