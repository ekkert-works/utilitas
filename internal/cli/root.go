package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/spf13/cobra"

	"github.com/ekkert/utilitas/internal/adapters/cache"
	"github.com/ekkert/utilitas/internal/adapters/git"
	"github.com/ekkert/utilitas/internal/adapters/npm"
	"github.com/ekkert/utilitas/internal/adapters/pypi"
	"github.com/ekkert/utilitas/internal/adapters/shell"
	"github.com/ekkert/utilitas/internal/onboarding"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/publish"
)

// NewRootCommand builds the utilitas CLI.
func NewRootCommand() *cobra.Command {
	var (
		root     string
		logLevel string
	)

	rootCmd := &cobra.Command{
		Use:          "utilitas",
		Short:        "Monorepo management tool",
		SilenceUsage: true,
	}
	rootCmd.PersistentFlags().StringVar(&root, "root", ".", "workspace root directory")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "warn", "telemetry log level on stderr: debug, info, warn, error")

	var (
		listJSON bool
		listAll  bool
	)
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List the projects utilitas manages",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunList(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), cmd.OutOrStdout(), listJSON, listAll)
		},
	}
	listCmd.Flags().BoolVar(&listJSON, "json", false, "emit JSON")
	listCmd.Flags().BoolVar(&listAll, "include-unconfigured", false, "include projects without a utilitas.yaml")

	var (
		graphFormat string
		graphJSON   bool
		graphAll    bool
	)
	graphCmd := &cobra.Command{
		Use:   "graph",
		Short: "Print the dependency graph as Graphviz DOT",
		RunE: func(cmd *cobra.Command, _ []string) error {
			logger := newLogger(cmd.ErrOrStderr(), logLevel)
			format := graphFormat
			if graphJSON {
				logger.Warn("the --json flag is deprecated, use --format=json")
				format = "json"
			}
			return RunGraph(logger, os.DirFS(root), cmd.OutOrStdout(), format, graphAll)
		},
	}
	graphCmd.Flags().StringVar(&graphFormat, "format", "dot", "output format: dot, json, or tree")
	graphCmd.Flags().BoolVar(&graphJSON, "json", false, "emit JSON")
	// --json predates --format; keep it working as a hidden alias. pflag's own
	// MarkDeprecated writes to stdout, which would corrupt piped JSON, so the
	// deprecation warning is logged to stderr in RunE instead.
	_ = graphCmd.Flags().MarkHidden("json")
	graphCmd.MarkFlagsMutuallyExclusive("json", "format")
	graphCmd.Flags().BoolVar(&graphAll, "include-unconfigured", false, "include projects without a utilitas.yaml")

	var (
		affectedJSON        bool
		affectedAll         bool
		affectedFiles       []string
		affectedCommitted   bool
		affectedStaged      bool
		affectedUncommitted bool
		base                string
		to                  string
	)
	affectedCmd := &cobra.Command{
		Use:   "affected",
		Short: "List projects affected by changes since the base branch",
		RunE: func(cmd *cobra.Command, _ []string) error {
			changed, err := changedFiles(root, changeSourceFlags{files: affectedFiles, base: base, to: to, committed: affectedCommitted, staged: affectedStaged, uncommitted: affectedUncommitted}, cmd.InOrStdin())
			if err != nil {
				return err
			}
			return RunAffected(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), changed, cmd.OutOrStdout(), affectedJSON, affectedAll)
		},
	}
	affectedCmd.Flags().BoolVar(&affectedJSON, "json", false, "emit JSON")
	affectedCmd.Flags().BoolVar(&affectedAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	affectedCmd.Flags().StringSliceVar(&affectedFiles, "files", nil, "use this explicit list of changed files instead of a git diff (repeat or comma-separate; - reads newline-separated paths from stdin)")
	affectedCmd.Flags().StringVar(&base, "base", "", "base branch to compare against (default: the repository's main or master)")
	affectedCmd.Flags().StringVar(&to, "to", "", "compare up to this ref instead of the working tree (a commit-to-commit diff)")
	affectedCmd.Flags().BoolVar(&affectedCommitted, "committed", false, "scope to changes committed on the branch (merge-base to HEAD), ignoring the working tree")
	affectedCmd.Flags().BoolVar(&affectedStaged, "staged", false, "scope to changes staged in the index (compared against HEAD)")
	affectedCmd.Flags().BoolVar(&affectedUncommitted, "uncommitted", false, "scope to uncommitted changes in the working tree (compared against HEAD)")

	var (
		runJSON        bool
		runAll         bool
		runFiles       []string
		runCommitted   bool
		runStaged      bool
		runUncommitted bool
		runBase        string
		runTo          string
		runJobs        int
		runTimeout     time.Duration
		runContinue    bool
	)
	runCmd := &cobra.Command{
		Use:   "run <task>",
		Short: "Run a task across affected projects with caching and parallelism",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			changed, err := changedFiles(root, changeSourceFlags{files: runFiles, base: runBase, to: runTo, committed: runCommitted, staged: runStaged, uncommitted: runUncommitted}, cmd.InOrStdin())
			if err != nil {
				return err
			}
			store := cache.New(filepath.Join(root, ".utilitas", "cache"))
			logger := newLogger(cmd.ErrOrStderr(), logLevel)
			return RunRun(cmd.Context(), logger, os.DirFS(root), changed, shell.Runner{}, store, args[0], runJobs, runTimeout, runContinue, cmd.OutOrStdout(), runJSON, runAll)
		},
	}
	runCmd.Flags().BoolVar(&runJSON, "json", false, "emit JSON")
	runCmd.Flags().BoolVar(&runAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	runCmd.Flags().StringSliceVar(&runFiles, "files", nil, "use this explicit list of changed files instead of a git diff (repeat or comma-separate; - reads newline-separated paths from stdin)")
	runCmd.Flags().StringVar(&runBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	runCmd.Flags().StringVar(&runTo, "to", "", "compare up to this ref instead of the working tree (a commit-to-commit diff)")
	runCmd.Flags().BoolVar(&runCommitted, "committed", false, "scope to changes committed on the branch (merge-base to HEAD), ignoring the working tree")
	runCmd.Flags().BoolVar(&runStaged, "staged", false, "scope to changes staged in the index (compared against HEAD)")
	runCmd.Flags().BoolVar(&runUncommitted, "uncommitted", false, "scope to uncommitted changes in the working tree (compared against HEAD)")
	runCmd.Flags().IntVar(&runJobs, "jobs", runtime.NumCPU(), "max concurrent tasks")
	runCmd.Flags().DurationVar(&runTimeout, "timeout", 0, "per-task timeout, for example 30s or 5m (0 disables it)")
	runCmd.Flags().BoolVar(&runContinue, "continue", false, "keep running a project's task even when a dependency's task failed, instead of skipping it")

	var (
		versionJSON  bool
		versionAll   bool
		versionWrite bool
		versionBase  string
	)
	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Print the planned version changes from conventional commits",
		RunE: func(cmd *cobra.Command, _ []string) error {
			mode, err := project.ReadVersioningMode(os.DirFS(root))
			if err != nil {
				return err
			}
			commits, opts, err := resolveRelease(root, versionBase, mode, versionAll)
			if err != nil {
				return err
			}
			var writeConfig func(path, content string) error
			if versionWrite {
				writeConfig = func(rel, content string) error {
					return os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte(content), 0o644)
				}
			}
			return RunVersion(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), commits, cmd.OutOrStdout(), versionJSON, versionAll, writeConfig, opts...)
		},
	}
	versionCmd.Flags().BoolVar(&versionJSON, "json", false, "emit JSON")
	versionCmd.Flags().BoolVar(&versionAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	versionCmd.Flags().BoolVar(&versionWrite, "write", false, "write the computed version back to each released project's utilitas.yaml")
	versionCmd.Flags().StringVar(&versionBase, "base", "", "base branch to compare against (default: the repository's main or master)")

	var (
		changelogAll  bool
		changelogBase string
	)
	changelogCmd := &cobra.Command{
		Use:   "changelog",
		Short: "Write per-project CHANGELOG.md files from conventional commits",
		RunE: func(cmd *cobra.Command, _ []string) error {
			mode, err := project.ReadVersioningMode(os.DirFS(root))
			if err != nil {
				return err
			}
			commits, opts, err := resolveRelease(root, changelogBase, mode, changelogAll)
			if err != nil {
				return err
			}
			return RunChangelog(newLogger(cmd.ErrOrStderr(), logLevel), root, commits, cmd.OutOrStdout(), changelogAll, opts...)
		},
	}
	changelogCmd.Flags().BoolVar(&changelogAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	changelogCmd.Flags().StringVar(&changelogBase, "base", "", "base branch to compare against (default: the repository's main or master)")

	var (
		tagAll  bool
		tagBase string
	)
	tagCmd := &cobra.Command{
		Use:   "tag",
		Short: "Create an annotated git tag for each released project",
		RunE: func(cmd *cobra.Command, _ []string) error {
			mode, err := project.ReadVersioningMode(os.DirFS(root))
			if err != nil {
				return err
			}
			commits, opts, err := resolveRelease(root, tagBase, mode, tagAll)
			if err != nil {
				return err
			}
			createTag := func(name, message string) error { return git.CreateTag(root, name, message) }
			return RunTag(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), commits, createTag, cmd.OutOrStdout(), tagAll, opts...)
		},
	}
	tagCmd.Flags().BoolVar(&tagAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	tagCmd.Flags().StringVar(&tagBase, "base", "", "base branch to compare against (default: the repository's main or master)")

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
			mode, err := project.ReadVersioningMode(os.DirFS(root))
			if err != nil {
				return err
			}
			commits, opts, err := resolveRelease(root, releaseBase, mode, releaseAll)
			if err != nil {
				return err
			}
			effects := ReleaseEffects{
				WriteFile: func(rel, content string) error {
					return os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte(content), 0o644)
				},
				TagExists: func(name string) (bool, error) { return git.TagExists(root, name) },
				CreateTag: func(name, message string) error { return git.CreateTag(root, name, message) },
				Commit:    func(message string, files []string) error { return git.CommitFiles(root, message, files) },
				Push:      func() error { return git.Push(root) },
			}
			logger := newLogger(cmd.ErrOrStderr(), logLevel)
			return RunRelease(logger, os.DirFS(root), commits, cmd.OutOrStdout(), releaseAll, releaseWrite, releasePush, effects, opts...)
		},
	}
	releaseCmd.Flags().BoolVar(&releaseAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	releaseCmd.Flags().BoolVar(&releaseWrite, "write", false, "apply the release: write versions and changelogs, commit, and tag")
	releaseCmd.Flags().BoolVar(&releasePush, "push", false, "push the release commit and tags to origin (requires --write)")
	releaseCmd.Flags().StringVar(&releaseBase, "base", "", "base branch to compare against (default: the repository's main or master)")

	var (
		publishAll   bool
		publishWrite bool
	)
	publishCmd := &cobra.Command{
		Use:   "publish",
		Short: "Publish released projects to their package registries",
		RunE: func(cmd *cobra.Command, _ []string) error {
			logger := newLogger(cmd.ErrOrStderr(), logLevel)
			publishers := map[publish.Kind]publish.Publisher{
				publish.Npm:  npm.Publisher{},
				publish.Pypi: pypi.Publisher{},
			}
			return RunPublish(logger, os.DirFS(root), publishers, cmd.OutOrStdout(), publishAll, publishWrite)
		},
	}
	publishCmd.Flags().BoolVar(&publishAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	publishCmd.Flags().BoolVar(&publishWrite, "write", false, "apply the publish: upload each released project to its registry")

	var ownersJSON bool
	ownersCmd := &cobra.Command{
		Use:   "owners <path>",
		Short: "Resolve the owners of a path from CODEOWNERS",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return RunOwners(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), args[0], cmd.OutOrStdout(), ownersJSON)
		},
	}
	ownersCmd.Flags().BoolVar(&ownersJSON, "json", false, "emit JSON")

	var onboardingDryRun bool
	onboardingCmd := &cobra.Command{
		Use:   "onboarding",
		Short: "Set up the workspace for utilitas and show example commands",
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, gitErr := exec.LookPath("git")
			prereqs := onboarding.Prerequisites{
				GitInstalled: gitErr == nil,
				BaseBranch:   git.DetectBaseBranch(root),
			}
			return RunOnboard(root, prereqs, onboardingDryRun, cmd.OutOrStdout())
		},
	}
	onboardingCmd.Flags().BoolVar(&onboardingDryRun, "dry-run", false, "preview the setup without modifying the workspace")

	validateCmd := &cobra.Command{
		Use:   "validate",
		Short: "Check every utilitas.yaml and the dependency graph they form",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunValidate(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), cmd.OutOrStdout())
		},
	}

	var checkJSON bool
	checkCmd := &cobra.Command{
		Use:   "check",
		Short: "Lint the workspace: dependency cycles and constraint rules",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunCheck(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), cmd.OutOrStdout(), checkJSON)
		},
	}
	checkCmd.Flags().BoolVar(&checkJSON, "json", false, "emit JSON")

	rootCmd.AddCommand(listCmd, graphCmd, affectedCmd, runCmd, versionCmd, changelogCmd, tagCmd, releaseCmd, publishCmd, ownersCmd, onboardingCmd, validateCmd, checkCmd)
	return rootCmd
}
