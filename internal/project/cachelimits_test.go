package project_test

import (
	"fmt"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ekkert/utilitas/internal/project"
)

func TestReadCacheLimitsParsesMaxSizeAndTTL(t *testing.T) {
	fsys := fstest.MapFS{
		"utilitas.yaml": &fstest.MapFile{Data: []byte("cache:\n  max_size: 1GiB\n  ttl: 720h\n")},
	}

	limits, err := project.ReadCacheLimits(fsys)
	if err != nil {
		t.Fatalf("ReadCacheLimits: %v", err)
	}

	if limits.MaxSize != 1<<30 {
		t.Errorf("MaxSize = %d, want %d", limits.MaxSize, 1<<30)
	}
	if limits.TTL != 720*time.Hour {
		t.Errorf("TTL = %v, want %v", limits.TTL, 720*time.Hour)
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
			if err != nil {
				t.Fatalf("ReadCacheLimits: %v", err)
			}
			if limits != (project.CacheLimits{}) {
				t.Errorf("limits = %+v, want the zero value (no limits)", limits)
			}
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
	}
	for _, c := range cases {
		t.Run(c.size, func(t *testing.T) {
			fsys := fstest.MapFS{
				"utilitas.yaml": &fstest.MapFile{Data: fmt.Appendf(nil, "cache:\n  max_size: %s\n", c.size)},
			}
			limits, err := project.ReadCacheLimits(fsys)
			if err != nil {
				t.Fatalf("ReadCacheLimits: %v", err)
			}
			if limits.MaxSize != c.want {
				t.Errorf("MaxSize for %q = %d, want %d", c.size, limits.MaxSize, c.want)
			}
		})
	}
}
