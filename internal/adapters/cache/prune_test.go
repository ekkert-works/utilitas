package cache_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/adapters/cache"
	"github.com/ekkert/utilitas/internal/task"
)

// setMtime backdates a cache entry so a prune sees a controlled age.
func setMtime(t *testing.T, dir, key string, when time.Time) {
	t.Helper()
	path := filepath.Join(dir, key+".json")
	require.NoErrorf(t, os.Chtimes(path, when, when), "Chtimes %s", key)
}

// entrySize returns the on-disk size of a cache entry.
func entrySize(t *testing.T, dir, key string) int64 {
	t.Helper()
	info, err := os.Stat(filepath.Join(dir, key+".json"))
	require.NoErrorf(t, err, "Stat %s", key)
	return info.Size()
}

func TestPruneRemovesEntriesPastTheTTL(t *testing.T) {
	dir := t.TempDir()
	store := cache.New(dir)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	require.NoError(t, store.Put("old", task.Result{Output: "stale"}), "Put old")
	require.NoError(t, store.Put("fresh", task.Result{Output: "recent"}), "Put fresh")
	setMtime(t, dir, "old", now.Add(-2*time.Hour))
	setMtime(t, dir, "fresh", now.Add(-10*time.Minute))
	oldSize := entrySize(t, dir, "old")

	// A zero max size disables size eviction, so only the TTL applies.
	removed, freed, err := store.Prune(0, time.Hour, now)
	require.NoError(t, err)

	_, oldOK := store.Get("old")
	assert.False(t, oldOK, "the expired entry should be gone after prune")
	_, freshOK := store.Get("fresh")
	assert.True(t, freshOK, "the entry within the TTL should survive")
	assert.Equal(t, 1, removed)
	assert.Equal(t, oldSize, freed, "freed should equal the removed entry's size")
}

func TestGetRefreshesModificationTimeOnAHit(t *testing.T) {
	dir := t.TempDir()
	store := cache.New(dir)

	require.NoError(t, store.Put("used", task.Result{Output: "value"}))
	// Backdate the entry so a refresh on read is observable.
	stale := time.Now().Add(-48 * time.Hour)
	setMtime(t, dir, "used", stale)

	_, ok := store.Get("used")
	require.True(t, ok, "Get missed a present entry")

	info, err := os.Stat(filepath.Join(dir, "used.json"))
	require.NoError(t, err)
	assert.Truef(t, info.ModTime().After(stale), "mtime %v should advance past the backdated %v after a hit", info.ModTime(), stale)
}

func TestPruneWithZeroLimitsRemovesNothing(t *testing.T) {
	dir := t.TempDir()
	store := cache.New(dir)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	payload := task.Result{Output: strings.Repeat("x", 1000)}
	for _, key := range []string{"a", "b"} {
		require.NoErrorf(t, store.Put(key, payload), "Put %s", key)
	}
	// Backdate both well into the past; with no TTL and no size cap, age and size
	// are irrelevant and nothing is removed.
	setMtime(t, dir, "a", now.Add(-1000*time.Hour))
	setMtime(t, dir, "b", now.Add(-1000*time.Hour))

	removed, freed, err := store.Prune(0, 0, now)
	require.NoError(t, err)

	assert.Zero(t, removed, "zero limits must remove no entries")
	assert.Zero(t, freed, "zero limits must free no bytes")
	_, aOK := store.Get("a")
	assert.True(t, aOK, "zero limits must not remove entries")
	_, bOK := store.Get("b")
	assert.True(t, bOK, "zero limits must not remove entries")
}

func TestPruneIgnoresFilesThatAreNotCacheEntries(t *testing.T) {
	dir := t.TempDir()
	store := cache.New(dir)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	require.NoError(t, store.Put("keep", task.Result{Output: strings.Repeat("x", 1000)}), "Put keep")
	keepSize := entrySize(t, dir, "keep")

	// A stray file and an in-flight temporary write, both larger than the entry.
	strays := map[string]string{
		"notes.txt": strings.Repeat("n", 5000),
		"tmp-12345": strings.Repeat("t", 5000),
	}
	for name, content := range strays {
		require.NoErrorf(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644), "write %s", name)
	}

	// A max that fits exactly the one entry. Were the strays counted, the entry
	// would be evicted; were they eligible, they would be removed.
	removed, _, err := store.Prune(keepSize, 0, now)
	require.NoError(t, err)

	assert.Zero(t, removed, "only .json entries are eligible")
	_, ok := store.Get("keep")
	assert.True(t, ok, "non-entry files must not count toward the size limit")
	for name := range strays {
		_, err := os.Stat(filepath.Join(dir, name))
		assert.NoErrorf(t, err, "stray file %s was removed", name)
	}
}

func TestPruneEvictsLeastRecentlyUsedOverTheSizeLimit(t *testing.T) {
	dir := t.TempDir()
	store := cache.New(dir)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// Three equal-sized entries, ordered oldest to newest by mtime.
	payload := task.Result{Output: strings.Repeat("x", 1000)}
	for _, key := range []string{"oldest", "middle", "newest"} {
		require.NoErrorf(t, store.Put(key, payload), "Put %s", key)
	}
	setMtime(t, dir, "oldest", now.Add(-3*time.Hour))
	setMtime(t, dir, "middle", now.Add(-2*time.Hour))
	setMtime(t, dir, "newest", now.Add(-1*time.Hour))
	size := entrySize(t, dir, "newest")

	// A max that fits one entry forces evicting the two oldest. A zero ttl disables expiry.
	removed, freed, err := store.Prune(size, 0, now)
	require.NoError(t, err)

	_, oldestOK := store.Get("oldest")
	assert.False(t, oldestOK, "the least-recently-used entry should be evicted first")
	_, middleOK := store.Get("middle")
	assert.False(t, middleOK, "the second least-recently-used entry should be evicted")
	_, newestOK := store.Get("newest")
	assert.True(t, newestOK, "the most-recently-used entry should survive")
	assert.Equal(t, 2, removed)
	assert.Equal(t, 2*size, freed)
}
