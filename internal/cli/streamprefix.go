package cli

import (
	"bytes"
	"io"
	"sync"

	"github.com/ekkert/utilitas/internal/project"
)

// linePrefixer writes to sink, prefixing each complete line with prefix. Writes
// are serialized by the shared mutex, so output from concurrently running tasks
// stays on whole, attributable lines. A trailing line without a newline is held
// until the next write or until Flush.
type linePrefixer struct {
	prefix string
	sink   io.Writer
	mu     *sync.Mutex
	buf    []byte
}

func (w *linePrefixer) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.buf = append(w.buf, p...)
	for {
		newline := bytes.IndexByte(w.buf, '\n')
		if newline < 0 {
			break
		}
		if err := w.writeLine(w.buf[:newline+1]); err != nil {
			return 0, err
		}
		w.buf = w.buf[newline+1:]
	}
	return len(p), nil
}

// Flush emits any buffered partial line, terminated with a newline.
func (w *linePrefixer) Flush() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if len(w.buf) == 0 {
		return nil
	}
	err := w.writeLine(append(w.buf, '\n'))
	w.buf = nil
	return err
}

// writeLine writes the prefix followed by line to the sink. The caller holds mu.
func (w *linePrefixer) writeLine(line []byte) error {
	if _, err := io.WriteString(w.sink, w.prefix); err != nil {
		return err
	}
	_, err := w.sink.Write(line)
	return err
}

// prefixStreams returns a factory that gives each project a writer streaming its
// output to sink, prefixed with the project name. All writers share one mutex so
// concurrent task output does not interleave mid-line.
func prefixStreams(sink io.Writer) func(project.Project) io.Writer {
	var mu sync.Mutex
	return func(p project.Project) io.Writer {
		return &linePrefixer{prefix: p.Name + " | ", sink: sink, mu: &mu}
	}
}
