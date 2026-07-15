// Package release plans and applies a release: the version bump, changelog, and
// tag for each released project, and the release side effects behind ports.
package release

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

const changelogFile = "CHANGELOG.md"

// ReleaseEffects are the side effects a release performs when applying. They are
// the outbound port the CLI wires to the real filesystem and git; tests pass
// fakes. All are invoked only when applying, never in a preview.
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

// ReleaseResult describes a release: the version plan, the files it writes, the
// single commit subject, the tags, and whether it pushed. In a preview the files,
// subject, and tags are what a write would produce, and nothing is applied.
type ReleaseResult struct {
	Entries       []version.PlanEntry
	Files         []string
	CommitSubject string
	Tags          []version.Tag
	Pushed        bool
}

// Release computes the version plan once and drives every release output from it.
// With write false it computes the plan and applies nothing. With write true it
// writes the versions and changelogs, records one release commit, and tags each
// released project; push then publishes the commit and tags. By default only
// opted-in projects are managed; includeAll considers every discovered project.
// An empty ReleaseResult (no entries) means there is nothing to release. The
// commit ranges are resolved from source according to the workspace's versioning
// mode.
func Release(fsys fs.FS, base string, includeAll, write, push bool, effects ReleaseEffects, source CommitSource) (ReleaseResult, error) {
	if push && !write {
		return ReleaseResult{}, errors.New("release --push requires --write")
	}
	projects, err := project.Managed(fsys, includeAll)
	if err != nil {
		return ReleaseResult{}, err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return ReleaseResult{}, err
	}
	cfg, commits, err := resolveReleaseRanges(fsys, projects, base, source)
	if err != nil {
		return ReleaseResult{}, err
	}
	entries, err := planEntries(projects, g, commits, cfg)
	if err != nil {
		return ReleaseResult{}, err
	}
	if len(entries) == 0 {
		return ReleaseResult{}, nil
	}

	message := releaseCommitMessage(entries)
	result := ReleaseResult{
		Entries:       entries,
		Files:         plannedReleaseFiles(entries),
		CommitSubject: strings.SplitN(message, "\n", 2)[0],
		Tags:          version.Tags(entries),
	}
	if !write {
		return result, nil
	}

	if err := ensureTagsAbsent(result.Tags, effects.TagExists); err != nil {
		return ReleaseResult{}, err
	}
	if _, err := ApplyVersions(fsys, entries, effects.WriteFile); err != nil {
		return ReleaseResult{}, err
	}
	if _, err := ApplyChangelogs(fsys, changelogFor(projects, entries, commits, cfg), effects.WriteFile); err != nil {
		return ReleaseResult{}, err
	}
	if err := effects.Commit(message, result.Files); err != nil {
		return ReleaseResult{}, err
	}
	for _, tag := range result.Tags {
		if err := effects.CreateTag(tag.Name, tag.Message); err != nil {
			return ReleaseResult{}, err
		}
	}
	if push {
		if err := effects.Push(); err != nil {
			return ReleaseResult{}, err
		}
		result.Pushed = true
	}
	return result, nil
}

// ApplyChangelogs prepends a release section to each released project's
// CHANGELOG.md, reading any existing content through fsys and writing the merged
// result through writeFile. It returns the changelog paths it wrote.
func ApplyChangelogs(fsys fs.FS, changelogs []version.ProjectChangelog, writeFile func(path, content string) error) ([]string, error) {
	var written []string
	for _, c := range changelogs {
		rel := path.Join(c.Project.Root, changelogFile)
		existing, err := readChangelog(fsys, rel)
		if err != nil {
			return written, err
		}
		merged := version.MergeIntoChangelog(existing, c.Section)
		if err := writeFile(rel, merged); err != nil {
			return written, err
		}
		written = append(written, rel)
	}
	return written, nil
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

// plannedReleaseFiles lists the workspace-relative files a release writes, in the
// order it writes them: each configured project's utilitas.yaml, then each
// configured Node or Python project's native manifest, then every released
// project's CHANGELOG.md. It is the set staged into the release commit and the
// set the preview reports.
func plannedReleaseFiles(entries []version.PlanEntry) []string {
	var files []string
	for _, e := range entries {
		if e.Project.Configured {
			files = append(files, path.Join(e.Project.Root, configFile))
		}
	}
	for _, e := range entries {
		if !e.Project.Configured {
			continue
		}
		if manifest, ok := nativeManifestFile(e.Project.Language); ok {
			files = append(files, path.Join(e.Project.Root, manifest))
		}
	}
	for _, e := range entries {
		files = append(files, path.Join(e.Project.Root, changelogFile))
	}
	return files
}

// nativeManifestFile returns the manifest a release rewrites for language, and
// whether that ecosystem has one to stage. Go publishes from its tag, so it has
// none.
func nativeManifestFile(language project.Language) (string, bool) {
	switch language {
	case project.Node:
		return packageJSONFile, true
	case project.Python:
		return pyprojectFile, true
	default:
		return "", false
	}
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
