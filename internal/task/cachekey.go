package task

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"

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

		key, err := projectKey(fsys, g, p, taskName, keys)
		if err != nil {
			return nil, err
		}
		keys[name] = key
	}
	return keys, nil
}

// projectKey folds a project's command, file hash, and dependency keys into one hash.
func projectKey(fsys fs.FS, g *graph.Graph, p project.Project, taskName string, keys map[string]string) (string, error) {
	files, err := hashFiles(fsys, p.Root)
	if err != nil {
		return "", err
	}
	command, _ := ResolveCommand(p, taskName)

	h := sha256.New()
	writeField(h, command)
	writeField(h, files)
	for _, dep := range g.Dependencies(p.Name) {
		writeField(h, keys[dep])
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// hashFiles hashes every file under root, including each file's path, in the
// deterministic lexical order that WalkDir visits.
func hashFiles(fsys fs.FS, root string) (string, error) {
	h := sha256.New()
	err := fs.WalkDir(fsys, root, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}

		content, err := fs.ReadFile(fsys, filePath)
		if err != nil {
			return err
		}
		writeField(h, filePath)
		h.Write(content)
		writeField(h, "")
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func writeField(h io.Writer, value string) {
	io.WriteString(h, value)
	io.WriteString(h, fieldSeparator)
}
