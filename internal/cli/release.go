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
	"github.com/spf13/cobra"
)

func init() { register(newReleaseCommand) }

func newReleaseCommand(a *app) *cobra.Command {
	var (
		releaseAll   bool
		releaseWrite bool
		releasePush  bool
		releaseBase  string
	)
	releaseCmd := &cobra.Command{
		Use:   "release",
		Short: "Release affected projects: bump versions, write changelogs, commit, and tag",
		RunE: func(cmd *cobra.Command, _ []string) error {
			mode, err := project.ReadVersioningMode(a.workspace())
			if err != nil {
				return err
			}
			commits, opts, err := resolveRelease(a.root, releaseBase, mode, releaseAll)
			if err != nil {
				return err
			}
			return RunRelease(a.logger(cmd.ErrOrStderr()), a.workspace(), commits, cmd.OutOrStdout(), releaseAll, releaseWrite, releasePush, a.releaseEffects(), opts...)
		},
	}
	releaseCmd.Flags().BoolVar(&releaseAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	releaseCmd.Flags().BoolVar(&releaseWrite, "write", false, "apply the release: write versions and changelogs, commit, and tag")
	releaseCmd.Flags().BoolVar(&releasePush, "push", false, "push the release commit and tags to origin (requires --write)")
	releaseCmd.Flags().StringVar(&releaseBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	return releaseCmd
}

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
func RunRelease(logger *slog.Logger, fsys fs.FS, commits []version.Commit, out io.Writer, includeAll, write, push bool, effects ReleaseEffects, opts ...ReleaseOption) error {
	if push && !write {
		return errors.New("release --push requires --write")
	}
	logger = loggerOrDiscard(logger)
	start := time.Now()

	cfg := newReleaseConfig(opts)
	projects, err := managedProjects(fsys, includeAll)
	if err != nil {
		return err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return err
	}
	entries, err := planEntries(projects, g, commits, cfg)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		fmt.Fprintln(out, "nothing to release")
		return nil
	}

	if !write {
		return writeReleasePreview(out, entries)
	}

	if err := ensureTagsAbsent(version.Tags(entries), effects.TagExists); err != nil {
		return err
	}

	if err := persistVersions(logger, fsys, entries, effects.WriteFile, start); err != nil {
		return err
	}
	if err := persistChangelogs(fsys, changelogFor(projects, entries, commits, cfg), effects.WriteFile); err != nil {
		return err
	}
	files := plannedReleaseFiles(entries)
	for _, f := range files {
		fmt.Fprintf(out, "wrote %s\n", f)
	}

	message := releaseCommitMessage(entries)
	if err := effects.Commit(message, files); err != nil {
		return err
	}
	fmt.Fprintf(out, "committed %s\n", strings.SplitN(message, "\n", 2)[0])

	tags := version.Tags(entries)
	for _, tag := range tags {
		if err := effects.CreateTag(tag.Name, tag.Message); err != nil {
			return err
		}
		fmt.Fprintf(out, "created %s\n", tag.Name)
	}
	if push {
		if err := effects.Push(); err != nil {
			return err
		}
		fmt.Fprintln(out, "pushed to origin")
	}

	logger.Info("released", "projects", len(entries), "tagged", len(tags), "pushed", push, "durationMs", time.Since(start).Milliseconds())
	return nil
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

// plannedReleaseFiles lists the workspace-relative files a release writes, in the
// order it writes them: each configured project's utilitas.yaml, then each
// configured Node project's package.json, then every released project's
// CHANGELOG.md. It is the set staged into the release commit and the set the
// preview reports.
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

// writeReleasePreview prints the version plan followed by the concrete actions a
// --write run would take: the files it would write, the commit it would make, and
// the tags it would create.
func writeReleasePreview(out io.Writer, entries []version.PlanEntry) error {
	if err := writeVersionText(out, entries); err != nil {
		return err
	}

	fmt.Fprintln(out, "\nWould write:")
	for _, f := range plannedReleaseFiles(entries) {
		fmt.Fprintf(out, "  %s\n", f)
	}
	subject := strings.SplitN(releaseCommitMessage(entries), "\n", 2)[0]
	fmt.Fprintf(out, "Would commit: %s\n", subject)
	fmt.Fprintln(out, "Would tag:")
	for _, tag := range version.Tags(entries) {
		fmt.Fprintf(out, "  %s\n", tag.Name)
	}
	return nil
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
func persistChangelogs(fsys fs.FS, changelogs []version.ProjectChangelog, writeFile func(path, content string) error) error {
	for _, c := range changelogs {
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
