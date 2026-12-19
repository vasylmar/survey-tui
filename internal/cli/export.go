package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/vasylmar/survey-tui/internal/survey"
)

func newExportCmd(flags *globalFlags) *cobra.Command {
	var (
		runID  int
		format string
	)
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Print the answers of a run",
		Long: `Prints the answers of a run with question titles, bodies and the chosen
option text. Without --run the latest run is exported.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := survey.Load(flags.file)
			if err != nil {
				return err
			}
			var (
				run *survey.Run
				ok  bool
			)
			if cmd.Flags().Changed("run") {
				if run, ok = s.Run(runID); !ok {
					return fmt.Errorf("run %d does not exist", runID)
				}
			} else if run, ok = s.LatestRun(); !ok {
				return errors.New("survey has no runs yet")
			}
			report := s.Report(run)

			switch format {
			case "json":
				return writeJSON(cmd.OutOrStdout(), report)
			case "md":
				return writeMarkdown(cmd.OutOrStdout(), report)
			default:
				return fmt.Errorf("unknown format %q, use json or md", format)
			}
		},
	}
	cmd.Flags().IntVar(&runID, "run", 0, "run id to export (default latest)")
	cmd.Flags().StringVar(&format, "format", "json", "output format: json or md")
	return cmd
}

func writeMarkdown(w io.Writer, r survey.Report) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# Survey run %d\n\n", r.RunID)
	fmt.Fprintf(&b, "- started: %s\n", r.Started.Format(survey.TimeLayout))
	fmt.Fprintf(&b, "- finished: %t\n", r.Finished)
	fmt.Fprintf(&b, "- answered: %d/%d\n", len(r.Answers), r.Total)
	for _, a := range r.Answers {
		fmt.Fprintf(&b, "\n## {%d} %s\n\nAnswer: [%d] %s\n", a.QuestionID, a.Title, a.Option, a.Answer)
	}
	if len(r.Unanswered) > 0 {
		ids := make([]string, len(r.Unanswered))
		for i, id := range r.Unanswered {
			ids[i] = fmt.Sprint(id)
		}
		fmt.Fprintf(&b, "\nUnanswered questions: %s\n", strings.Join(ids, ", "))
	}
	_, err := io.WriteString(w, b.String())
	return err
}
