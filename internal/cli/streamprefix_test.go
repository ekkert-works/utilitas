package cli

import (
	"bytes"
	"io"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLinePrefixerPrefixesEachLineAcrossWrites(t *testing.T) {
	var sink bytes.Buffer
	var mu sync.Mutex
	w := &linePrefixer{prefix: "api | ", sink: &sink, mu: &mu}

	io.WriteString(w, "first\nsec")
	io.WriteString(w, "ond\n")

	want := "api | first\napi | second\n"
	assert.Equal(t, want, sink.String())
}

func TestLinePrefixerFlushesTrailingPartialLine(t *testing.T) {
	var sink bytes.Buffer
	var mu sync.Mutex
	w := &linePrefixer{prefix: "api | ", sink: &sink, mu: &mu}

	io.WriteString(w, "no trailing newline")
	require.NoError(t, w.Flush())

	want := "api | no trailing newline\n"
	assert.Equal(t, want, sink.String())
}
