package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/ekkert/utilitas/internal/onboarding"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/spf13/cobra"
)

func init() { register(newOnboardingCommand) }

func newOnboardingCommand(a *app) *cobra.Command {
	var onboardingDryRun bool
	onboardingCmd := &cobra.Command{
		Use:   "onboarding",
		Short: "Set up the workspace for utilitas and show example commands",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunOnboard(a.root, a.onboardingPrerequisites(), onboardingDryRun, cmd.OutOrStdout())
		},
	}
	onboardingCmd.Flags().BoolVar(&onboardingDryRun, "dry-run", false, "preview the setup without modifying the workspace")
	return onboardingCmd
}

// RunOnboard sets up the workspace at root for utilitas: it reports
// prerequisites, applies the pending setup actions (unless dryRun), and prints
// example commands. It never overwrites existing files.
func RunOnboard(root string, prereqs onboarding.Prerequisites, dryRun bool, out io.Writer) error {
	fsys := os.DirFS(root)
	projects, err := project.Discover(fsys)
	if err != nil {
		return err
	}
	actions, err := onboarding.Plan(fsys, projects)
	if err != nil {
		return err
	}

	writePrerequisites(out, prereqs)

	fmt.Fprintln(out, "\nSetup:")
	for _, action := range actions {
		if err := applyAction(out, root, action, dryRun); err != nil {
			return err
		}
	}

	fmt.Fprintln(out, "\nTry:")
	for _, example := range onboarding.Examples(projects) {
		fmt.Fprintf(out, "  %s\n", example)
	}
	return nil
}

func writePrerequisites(out io.Writer, prereqs onboarding.Prerequisites) {
	fmt.Fprintln(out, "Prerequisites:")
	fmt.Fprintf(out, "  git installed: %s\n", yesNo(prereqs.GitInstalled))
	fmt.Fprintf(out, "  base branch:   %s\n", orNone(prereqs.BaseBranch))
}

func applyAction(out io.Writer, root string, action onboarding.Action, dryRun bool) error {
	switch {
	case !action.Pending:
		fmt.Fprintf(out, "  skip    %s\n", action.Description)
	case dryRun:
		fmt.Fprintf(out, "  plan    %s (%s)\n", action.Description, action.Path)
	default:
		if err := writeUnder(root, action.Path, action.Content); err != nil {
			return err
		}
		fmt.Fprintf(out, "  create  %s (%s)\n", action.Description, action.Path)
	}
	return nil
}

func writeUnder(root, relPath, content string) error {
	full := filepath.Join(root, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, []byte(content), 0o644)
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func orNone(s string) string {
	if s == "" {
		return "(none detected)"
	}
	return s
}
