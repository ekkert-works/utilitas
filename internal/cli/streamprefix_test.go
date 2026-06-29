package cli

import (
	"bytes"
	"io"
	"sync"
	"testing"
)

func TestLinePrefixerPrefixesEachLineAcrossWrites(t *testing.T) {
	var sink bytes.Buffer
	var mu sync.Mutex
	w := &linePrefixer{prefix: "api | ", sink: &sink, mu: &mu}

	io.WriteString(w, "first\nsec")
	io.WriteString(w, "ond\n")

	want := "api | first\napi | second\n"
	if sink.String() != want {
		t.Errorf("got %q, want %q", sink.String(), want)
	}
}

func TestLinePrefixerFlushesTrailingPartialLine(t *testing.T) {
	var sink bytes.Buffer
	var mu sync.Mutex
	w := &linePrefixer{prefix: "api | ", sink: &sink, mu: &mu}

	io.WriteString(w, "no trailing newline")
	if err := w.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	want := "api | no trailing newline\n"
	if sink.String() != want {
		t.Errorf("got %q, want %q", sink.String(), want)
	}
}
