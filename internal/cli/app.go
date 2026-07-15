package cli

import (
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/ekkert/utilitas/internal/adapters/cache"
	"github.com/ekkert/utilitas/internal/adapters/git"
	"github.com/ekkert/utilitas/internal/adapters/npm"
	"github.com/ekkert/utilitas/internal/adapters/pypi"
	"github.com/ekkert/utilitas/internal/adapters/shell"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/prunecache"
	"github.com/ekkert/utilitas/internal/publish"
	"github.com/ekkert/utilitas/internal/task"
	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
)

// app is the composition root shared by every subcommand. It carries the
// workspace root and telemetry level bound to the persistent flags, and builds
// the concrete adapters each command needs from them. Construction stays here so
// the command files hold wiring, not adapters.
type app struct {
	root     string
	logLevel string
}

// logger builds the telemetry logger for a run, writing to errOut at the
// configured level.
func (a *app) logger(errOut io.Writer) *slog.Logger {
	return newLogger(errOut, a.logLevel)
}

// workspace opens the workspace root as a filesystem.
func (a *app) workspace() fs.FS {
	return os.DirFS(a.root)
}

// runner builds the command runner that executes tasks.
func (a *app) runner() task.Runner {
	return shell.Runner{}
}

// cacheDir is the on-disk task cache location under the workspace root.
func (a *app) cacheDir() string {
	return filepath.Join(a.root, ".utilitas", "cache")
}

// cache builds the on-disk cache store under the workspace root.
func (a *app) cache() task.CacheStore {
	return cache.New(a.cacheDir())
}

// cachePruner wires the cache prune to the on-disk cache adapter, resolving the
// current time at the edge so the use case stays clock-free.
func (a *app) cachePruner() prunecache.CachePruner {
	store := cache.New(a.cacheDir())
	return prunecache.CachePruner{
		Prune: func(limits project.CacheLimits) (prunecache.CachePruneResult, error) {
			removed, freed, err := store.Prune(limits.MaxSize, limits.TTL, time.Now())
			return prunecache.CachePruneResult{Removed: removed, BytesFreed: freed}, err
		},
	}
}

// publishers maps each registry kind to its publisher adapter.
func (a *app) publishers() map[publish.Kind]publish.Publisher {
	return map[publish.Kind]publish.Publisher{
		publish.Npm:  npm.Publisher{},
		publish.Pypi: pypi.Publisher{},
	}
}

// writeFile writes content to a workspace-relative path.
func (a *app) writeFile(rel, content string) error {
	return os.WriteFile(filepath.Join(a.root, filepath.FromSlash(rel)), []byte(content), 0o644)
}

// createTag creates an annotated git tag in the workspace.
func (a *app) createTag(name, message string) error {
	return git.CreateTag(a.root, name, message)
}

// commitSource wires the release-range reads to git: the commits in a range and
// the most recent release and per-project tags. It is the read-side counterpart of
// releaseEffects.
func (a *app) commitSource() usecases.CommitSource {
	return usecases.CommitSource{
		Commits:              func(ref string) ([]version.Commit, error) { return commitsFrom(a.root, ref) },
		MostRecentTag:        func() (string, bool, error) { return git.MostRecentTag(a.root) },
		MostRecentProjectTag: func(name string) (string, bool, error) { return git.MostRecentProjectTag(a.root, name) },
	}
}

// commitsFrom returns the commits in the range starting at ref, converting the git
// adapter's commits into the version domain's. An empty ref is the full history
// reachable from HEAD.
func commitsFrom(root, ref string) ([]version.Commit, error) {
	gitCommits, err := git.Commits(root, ref)
	if err != nil {
		return nil, err
	}
	commits := make([]version.Commit, len(gitCommits))
	for i, c := range gitCommits {
		commits[i] = version.Commit{Subject: c.Subject, Body: c.Body, Files: c.Files}
	}
	return commits, nil
}

// releaseEffects wires the release side effects to the real filesystem and git.
func (a *app) releaseEffects() usecases.ReleaseEffects {
	return usecases.ReleaseEffects{
		WriteFile: a.writeFile,
		TagExists: func(name string) (bool, error) { return git.TagExists(a.root, name) },
		CreateTag: a.createTag,
		Commit:    func(message string, files []string) error { return git.CommitFiles(a.root, message, files) },
		Push:      func() error { return git.Push(a.root) },
	}
}
