package cache_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/adapters/cache"
	"github.com/ekkert/utilitas/internal/task"
)

// outputSizes covers an empty result and a large captured output, which drives
// the JSON encode/decode cost on both read and write.
var outputSizes = []struct {
	name  string
	bytes int
}{
	{"small", 0},
	{"large", 1 << 20},
}

func BenchmarkStorePut(b *testing.B) {
	for _, size := range outputSizes {
		result := task.Result{Output: strings.Repeat("x", size.bytes)}
		b.Run(size.name, func(b *testing.B) {
			store := cache.New(b.TempDir())
			b.ReportAllocs()
			for b.Loop() {
				if err := store.Put("bench", result); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkStoreGet(b *testing.B) {
	for _, size := range outputSizes {
		result := task.Result{Output: strings.Repeat("x", size.bytes)}
		b.Run(size.name, func(b *testing.B) {
			store := cache.New(b.TempDir())
			require.NoError(b, store.Put("bench", result))
			b.ReportAllocs()
			for b.Loop() {
				if _, ok := store.Get("bench"); !ok {
					b.Fatal("expected a cache hit")
				}
			}
		})
	}
}
