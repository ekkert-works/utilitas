package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

// ReleaseEffects are the side effects RunRelease performs when applying a
// release. They are the edge ports the CLI wires to the real filesystem and git;
// tests pass fakes. All are invoked only when applying, never in a preview.
type ReleaseEffects struct {
	// WriteFile writes content to a workspace-relative path.
	WriteFile func(path, content string) error
	// TagExists reports whether a tag already exists, for the pre-flight check.
	TagExists func(name string) (bool, error)
	// CreateTag creates an annotated tag on the current commit.
	CreateTag func(name, message string) error
	// Commit stages the given files and records one commit carrying message.
	Commit func(message string, files []string) error
	// Push publishes the release commit and tags to the remote.
	Push func() error
}

// RunRelease is the one-stop-shop release: it computes the version plan once and
// drives every release output from it. By default it previews the plan and
// changes nothing; write applies it (version write-back, changelogs, one release
// commit, then a tag per released project) and push publishes the result.
func RunRelease(logger *slog.Logger, fsys fs.FS, commits []version.Commit, out io.Writer, includeAll, write, push bool, effects ReleaseEffects) error {
	if push && !write {
		return errors.New("release --push requires --write")
	}
	logger = loggerOrDiscard(logger)
	start := time.Now()

	projects, err := managedProjects(fsys, includeAll)
	if err != nil {
		return err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return err
	}
	entries, err := version.Plan(projects, g, commits)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		fmt.Fprintln(out, "nothing to release")
		return nil
	}

	if !write {
		return writeVersionText(out, entries)
	}

	if err := ensureTagsAbsent(version.Tags(entries), effects.TagExists); err != nil {
		return err
	}

	var staged []string
	record := func(rel, content string) error {
		staged = append(staged, rel)
		return effects.WriteFile(rel, content)
	}
	if err := persistVersions(logger, fsys, entries, record, start); err != nil {
		return err
	}
	if err := persistChangelogs(fsys, projects, entries, commits, record); err != nil {
		return err
	}
	if err := effects.Commit(releaseCommitMessage(entries), staged); err != nil {
		return err
	}
	for _, tag := range version.Tags(entries) {
		if err := effects.CreateTag(tag.Name, tag.Message); err != nil {
			return err
		}
	}
	if !push {
		return nil
	}
	return effects.Push()
}

// releaseCommitMessage builds the message for the single release commit. It
// carries a chore(release) type, which never triggers a version bump. A lone
// release becomes the subject; several are summarized by count with each release
// listed in the body.
func releaseCommitMessage(entries []version.PlanEntry) string {
	tags := version.Tags(entries)
	if len(tags) == 1 {
		return "chore(release): " + tags[0].Name
	}

	lines := []string{"chore(release): release " + strconv.Itoa(len(tags)) + " projects", ""}
	for _, t := range tags {
		lines = append(lines, "- "+t.Name)
	}
	return strings.Join(lines, "\n")
}

// ensureTagsAbsent fails if any target tag already exists, the pre-flight that
// keeps a release all-or-nothing: it aborts before the first write rather than
// leaving files written and committed when a later tag would collide.
func ensureTagsAbsent(tags []version.Tag, tagExists func(name string) (bool, error)) error {
	for _, tag := range tags {
		exists, err := tagExists(tag.Name)
		if err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("tag %s already exists", tag.Name)
		}
	}
	return nil
}

// persistChangelogs prepends a release section to each released project's
// CHANGELOG.md, reading any existing content through fsys and writing the merged
// result through writeFile.
func persistChangelogs(fsys fs.FS, projects []project.Project, entries []version.PlanEntry, commits []version.Commit, writeFile func(path, content string) error) error {
	for _, c := range version.Changelog(projects, entries, commits) {
		rel := path.Join(c.Project.Root, changelogFile)
		existing, err := readChangelog(fsys, rel)
		if err != nil {
			return err
		}
		merged := version.MergeIntoChangelog(existing, c.Section)
		if err := writeFile(rel, merged); err != nil {
			return err
		}
	}
	return nil
}

// readChangelog returns the current CHANGELOG.md content, or the empty string
// when the project has none yet.
func readChangelog(fsys fs.FS, rel string) (string, error) {
	data, err := fs.ReadFile(fsys, rel)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return string(data), nil
}
