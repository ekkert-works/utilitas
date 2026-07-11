package project_test

import (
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
