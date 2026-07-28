package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/ekkert/utilitas/internal/owners"
	"github.com/ekkert/utilitas/internal/validateowners"
	"github.com/spf13/cobra"
)

func newOwnersValidateCommand(a *app) *cobra.Command {
	var validateJSON bool
	validateCmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate the workspace CODEOWNERS file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunOwnersValidate(a.logger(cmd.ErrOrStderr()), a.workspace(), cmd.OutOrStdout(), validateJSON)
		},
	}
	validateCmd.Flags().BoolVar(&validateJSON, "json", false, "emit JSON")
	return validateCmd
}

// RunOwnersValidate validates the workspace's CODEOWNERS file and writes the
// problems to out. A non-empty set of problems is returned as an error so the
// command exits non-zero.
func RunOwnersValidate(logger *slog.Logger, fsys fs.FS, out io.Writer, asJSON bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	problems, err := validateowners.ValidateOwners(fsys)
	if err != nil {
		return err
	}
	logger.Info("validated CODEOWNERS", "problems", len(problems), "durationMs", time.Since(start).Milliseconds())

	if asJSON {
		return writeOwnersValidateJSON(out, problems)
	}
	return writeOwnersValidateText(out, problems)
}

func writeOwnersValidateText(out io.Writer, problems []owners.Problem) error {
	if len(problems) == 0 {
		_, err := fmt.Fprintln(out, "no CODEOWNERS problems found")
		return err
	}
	for _, problem := range problems {
		if _, err := fmt.Fprintf(out, "line %d: %s: %s\n", problem.Line, problem.Kind, describeProblem(problem)); err != nil {
			return err
		}
	}
	return ownersProblemsError(problems)
}

// describeProblem renders a human-readable explanation of a single problem.
func describeProblem(problem owners.Problem) string {
	switch problem.Kind {
	case owners.Malformed:
		return fmt.Sprintf("pattern %q has no owner", problem.Pattern)
	case owners.InvalidOwner:
		return fmt.Sprintf("owner %q is not a handle, team, or email", problem.Owner)
	case owners.UnsupportedPattern:
		return fmt.Sprintf("pattern %q uses a form CODEOWNERS does not support, so the line is skipped", problem.Pattern)
	case owners.Shadowed:
		return fmt.Sprintf("pattern %q is covered by a later rule", problem.Pattern)
	default:
		return string(problem.Kind)
	}
}

// ownerProblemView is the JSON shape of a single CODEOWNERS problem.
type ownerProblemView struct {
	Line    int    `json:"line"`
	Kind    string `json:"kind"`
	Pattern string `json:"pattern"`
	Owner   string `json:"owner,omitempty"`
}

// ownersValidateView is the JSON shape of the whole validation outcome.
type ownersValidateView struct {
	Problems []ownerProblemView `json:"problems"`
}

func writeOwnersValidateJSON(out io.Writer, problems []owners.Problem) error {
	view := ownersValidateView{Problems: make([]ownerProblemView, 0, len(problems))}
	for _, problem := range problems {
		view.Problems = append(view.Problems, ownerProblemView{
			Line:    problem.Line,
			Kind:    string(problem.Kind),
			Pattern: problem.Pattern,
			Owner:   problem.Owner,
		})
	}

	encoded, err := json.MarshalIndent(view, "", "  ")
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out, string(encoded)); err != nil {
		return err
	}
	return ownersProblemsError(problems)
}

// ownersProblemsError returns a non-nil error naming the problem count when any
// problem was found, and nil otherwise.
func ownersProblemsError(problems []owners.Problem) error {
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("%d CODEOWNERS problem(s)", len(problems))
}
