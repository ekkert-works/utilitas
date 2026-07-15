package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"time"

	"github.com/ekkert/utilitas/internal/graphdetail"
	"github.com/spf13/cobra"
)

func newGraphWhyCommand(a *app) *cobra.Command {
	var (
		whyFormat string
		whyAll    bool
	)
	whyCmd := &cobra.Command{
		Use:   "why <from> <to>",
		Short: "Show the dependency path from one project to another",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return RunGraphWhy(a.logger(cmd.ErrOrStderr()), a.workspace(), cmd.OutOrStdout(), args[0], args[1], whyFormat, whyAll)
		},
	}
	whyCmd.Flags().StringVar(&whyFormat, "format", "text", "output format: text or json")
	whyCmd.Flags().BoolVar(&whyAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	return whyCmd
}

// RunGraphWhy resolves the dependency path from one project to another and writes
// it to out in the given format.
func RunGraphWhy(logger *slog.Logger, fsys fs.FS, out io.Writer, from, to, format string, includeAll bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	result, err := graphdetail.WhyPath(fsys, from, to, includeAll)
	if err != nil {
		return err
	}
	logger.Info("resolved dependency path", "from", from, "to", to, "found", result.Path != nil, "durationMs", time.Since(start).Milliseconds())

	switch format {
	case "text":
		return writeWhyText(out, result)
	case "json":
		return writeWhyJSON(out, result)
	default:
		return fmt.Errorf("unknown format %q (want text or json)", format)
	}
}

func writeWhyText(out io.Writer, result graphdetail.DependencyPath) error {
	if result.Path != nil {
		_, err := fmt.Fprintln(out, strings.Join(result.Path, " -> "))
		return err
	}
	message := fmt.Sprintf("no dependency path from %s to %s", result.From, result.To)
	if result.ReverseExists {
		message += fmt.Sprintf("; %s depends on %s", result.To, result.From)
	}
	_, err := fmt.Fprintln(out, message)
	return err
}

// whyView is the JSON shape of a dependency-path query.
type whyView struct {
	From          string   `json:"from"`
	To            string   `json:"to"`
	Path          []string `json:"path"`
	ReverseExists bool     `json:"reverseExists"`
}

func writeWhyJSON(out io.Writer, result graphdetail.DependencyPath) error {
	view := whyView{
		From:          result.From,
		To:            result.To,
		Path:          orEmpty(result.Path),
		ReverseExists: result.ReverseExists,
	}
	encoded, err := json.MarshalIndent(view, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(encoded))
	return err
}
