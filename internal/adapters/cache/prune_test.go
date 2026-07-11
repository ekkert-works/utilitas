package cache_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ekkert/utilitas/internal/adapters/cache"
	"github.com/ekkert/utilitas/internal/task"
)

// setMtime backdates a cache entry so a prune sees a controlled age.
func setMtime(t *testing.T, dir, key string, when time.Time) {
	t.Helper()
	path := filepath.Join(dir, key+".json")
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatalf("Chtimes %s: %v", key, err)
	}
}

// entrySize returns the on-disk size of a cache entry.
func entrySize(t *testing.T, dir, key string) int64 {
	t.Helper()
	info, err := os.Stat(filepath.Join(dir, key+".json"))
	if err != nil {
		t.Fatalf("Stat %s: %v", key, err)
	}
	return info.Size()
}

func TestPruneRemovesEntriesPastTheTTL(t *testing.T) {
	dir := t.TempDir()
	store := cache.New(dir)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	if err := store.Put("old", task.Result{Output: "stale"}); err != nil {
		t.Fatalf("Put old: %v", err)
	}
	if err := store.Put("fresh", task.Result{Output: "recent"}); err != nil {
		t.Fatalf("Put fresh: %v", err)
	}
	setMtime(t, dir, "old", now.Add(-2*time.Hour))
	setMtime(t, dir, "fresh", now.Add(-10*time.Minute))
	oldSize := entrySize(t, dir, "old")

	// A zero max size disables size eviction, so only the TTL applies.
	removed, freed, err := store.Prune(0, time.Hour, now)
	if err != nil {
		t.Fatalf("Prune: %v", err)
	}

	if _, ok := store.Get("old"); ok {
		t.Error("Get(old) hit after prune; the expired entry should be gone")
	}
	if _, ok := store.Get("fresh"); !ok {
		t.Error("Get(fresh) missed after prune; the entry within the TTL should survive")
	}
	if removed != 1 {
		t.Errorf("removed = %d, want 1", removed)
	}
	if freed != oldSize {
		t.Errorf("freed = %d, want %d (the removed entry's size)", freed, oldSize)
	}
}
