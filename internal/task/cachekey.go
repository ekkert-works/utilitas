package task

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"runtime"
	"sync"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// fieldSeparator delimits the parts folded into a cache key, so distinct inputs
// cannot collide by concatenation.
const fieldSeparator = "\x00"

// CacheKeys returns a cache key per project for the given task. A project's key
// folds in the hash of its source files, its resolved command, and the cache
// keys of its dependencies. A change anywhere upstream changes the key, which
// keeps the cache transitively correct.
func CacheKeys(fsys fs.FS, g *graph.Graph, projects []project.Project, taskName string) (map[string]string, error) {
	fileHashes, err := hashAllFiles(fsys, projects)
	if err != nil {
		return nil, err
	}

	byName := make(map[string]project.Project, len(projects))
	for _, p := range projects {
		byName[p.Name] = p
	}

	keys := make(map[string]string, len(projects))
	// Topological order guarantees a project's dependencies are keyed first.
	for _, name := range g.TopologicalOrder() {
		p, ok := byName[name]
		if !ok {
			continue
		}
		keys[name] = assembleKey(g, p, taskName, fileHashes[p.Name], keys)
	}
	return keys, nil
}

// hashAllFiles hashes each project's files concurrently. A file hash depends only
// on the project's own files, not on the dependency graph, so the hashes can be
// computed in parallel before the keys are assembled. Concurrency is bounded by
// the number of CPUs.
func hashAllFiles(fsys fs.FS, projects []project.Project) (map[string]string, error) {
	hashes := make([]string, len(projects))
	errs := make([]error, len(projects))

	slots := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for i, p := range projects {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			hashes[i], errs[i] = hashFiles(fsys, p.Root)
		})
	}
	wg.Wait()

	byName := make(map[string]string, len(projects))
	for i, p := range projects {
		if errs[i] != nil {
			return nil, errs[i]
		}
		byName[p.Name] = hashes[i]
	}
	return byName, nil
}

// assembleKey folds a project's command, its precomputed file hash, and the keys
// of its dependencies into one hash. The dependency keys must already be present
// in keys, which topological order guarantees.
func assembleKey(g *graph.Graph, p project.Project, taskName, fileHash string, keys map[string]string) string {
	command, _ := ResolveCommand(p, taskName)

	h := sha256.New()
	writeField(h, command)
	writeField(h, fileHash)
	for _, dep := range g.Dependencies(p.Name) {
		writeField(h, keys[dep])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// hashFiles hashes every non-ignored file under root, including each file's
// path, in the deterministic lexical order that WalkFiles visits. Files a
// .gitignore excludes, such as node_modules, are not part of the key.
// hashCopyBuffers holds reusable read buffers so streaming a file into the hash
// costs no per-file allocation and holds no more than one buffer per concurrent
// hash, instead of a buffer sized to each file as reading it whole would.
var hashCopyBuffers = sync.Pool{New: func() any {
	buf := make([]byte, 32*1024)
	return &buf
}}

func hashFiles(fsys fs.FS, root string) (string, error) {
	h := sha256.New()
	bufPtr := hashCopyBuffers.Get().(*[]byte)
	defer hashCopyBuffers.Put(bufPtr)
	buf := *bufPtr

	err := project.WalkFiles(fsys, root, func(filePath string) error {
		file, err := fsys.Open(filePath)
		if err != nil {
			return err
		}
		defer file.Close()

		writeField(h, filePath)
		if err := streamInto(h, file, buf); err != nil {
			return err
		}
		writeField(h, "")
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// streamInto copies src into h through buf. It reads in fixed-size chunks rather
// than via io.Copy, whose generic WriterTo path (which os files take) allocates
// its own buffer per call and would defeat the reuse buf provides.
func streamInto(h io.Writer, src io.Reader, buf []byte) error {
	for {
		n, readErr := src.Read(buf)
		if n > 0 {
			h.Write(buf[:n])
		}
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}

func writeField(h io.Writer, value string) {
	io.WriteString(h, value)
	io.WriteString(h, fieldSeparator)
}
