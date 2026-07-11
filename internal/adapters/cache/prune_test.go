package cache_test

import (
	"os"
	"path/filepath"
	"strings"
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

func TestGetRefreshesModificationTimeOnAHit(t *testing.T) {
	dir := t.TempDir()
	store := cache.New(dir)

	if err := store.Put("used", task.Result{Output: "value"}); err != nil {
		t.Fatalf("Put: %v", err)
	}
	// Backdate the entry so a refresh on read is observable.
	stale := time.Now().Add(-48 * time.Hour)
	setMtime(t, dir, "used", stale)

	if _, ok := store.Get("used"); !ok {
		t.Fatal("Get missed a present entry")
	}

	info, err := os.Stat(filepath.Join(dir, "used.json"))
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if !info.ModTime().After(stale) {
		t.Errorf("mtime = %v, want it advanced past the backdated %v after a hit", info.ModTime(), stale)
	}
}

func TestPruneWithZeroLimitsRemovesNothing(t *testing.T) {
	dir := t.TempDir()
	store := cache.New(dir)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	payload := task.Result{Output: strings.Repeat("x", 1000)}
	for _, key := range []string{"a", "b"} {
		if err := store.Put(key, payload); err != nil {
			t.Fatalf("Put %s: %v", key, err)
		}
	}
	// Backdate both well into the past; with no TTL and no size cap, age and size
	// are irrelevant and nothing is removed.
	setMtime(t, dir, "a", now.Add(-1000*time.Hour))
	setMtime(t, dir, "b", now.Add(-1000*time.Hour))

	removed, freed, err := store.Prune(0, 0, now)
	if err != nil {
		t.Fatalf("Prune: %v", err)
	}

	if removed != 0 || freed != 0 {
		t.Errorf("Prune(0, 0) removed %d entries freeing %d bytes, want 0 and 0", removed, freed)
	}
	if _, ok := store.Get("a"); !ok {
		t.Error("Get(a) missed; zero limits must not remove entries")
	}
	if _, ok := store.Get("b"); !ok {
		t.Error("Get(b) missed; zero limits must not remove entries")
	}
}

func TestPruneIgnoresFilesThatAreNotCacheEntries(t *testing.T) {
	dir := t.TempDir()
	store := cache.New(dir)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	if err := store.Put("keep", task.Result{Output: strings.Repeat("x", 1000)}); err != nil {
		t.Fatalf("Put keep: %v", err)
	}
	keepSize := entrySize(t, dir, "keep")

	// A stray file and an in-flight temporary write, both larger than the entry.
	strays := map[string]string{
		"notes.txt": strings.Repeat("n", 5000),
		"tmp-12345": strings.Repeat("t", 5000),
	}
	for name, content := range strays {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	// A max that fits exactly the one entry. Were the strays counted, the entry
	// would be evicted; were they eligible, they would be removed.
	removed, _, err := store.Prune(keepSize, 0, now)
	if err != nil {
		t.Fatalf("Prune: %v", err)
	}

	if removed != 0 {
		t.Errorf("removed = %d, want 0; only .json entries are eligible", removed)
	}
	if _, ok := store.Get("keep"); !ok {
		t.Error("Get(keep) missed; non-entry files must not count toward the size limit")
	}
	for name := range strays {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("stray file %s was removed: %v", name, err)
		}
	}
}

func TestPruneEvictsLeastRecentlyUsedOverTheSizeLimit(t *testing.T) {
	dir := t.TempDir()
	store := cache.New(dir)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// Three equal-sized entries, ordered oldest to newest by mtime.
	payload := task.Result{Output: strings.Repeat("x", 1000)}
	for _, key := range []string{"oldest", "middle", "newest"} {
		if err := store.Put(key, payload); err != nil {
			t.Fatalf("Put %s: %v", key, err)
		}
	}
	setMtime(t, dir, "oldest", now.Add(-3*time.Hour))
	setMtime(t, dir, "middle", now.Add(-2*time.Hour))
	setMtime(t, dir, "newest", now.Add(-1*time.Hour))
	size := entrySize(t, dir, "newest")

	// A max that fits one entry forces evicting the two oldest. A zero ttl disables expiry.
	removed, freed, err := store.Prune(size, 0, now)
	if err != nil {
		t.Fatalf("Prune: %v", err)
	}

	if _, ok := store.Get("oldest"); ok {
		t.Error("Get(oldest) hit; the least-recently-used entry should be evicted first")
	}
	if _, ok := store.Get("middle"); ok {
		t.Error("Get(middle) hit; the second least-recently-used entry should be evicted")
	}
	if _, ok := store.Get("newest"); !ok {
		t.Error("Get(newest) missed; the most-recently-used entry should survive")
	}
	if removed != 2 {
		t.Errorf("removed = %d, want 2", removed)
	}
	if freed != 2*size {
		t.Errorf("freed = %d, want %d", freed, 2*size)
	}
}
