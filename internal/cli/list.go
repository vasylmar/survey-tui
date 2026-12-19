package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/vasylmar/survey-tui/internal/survey"
)

type listing struct {
	Questions []questionItem `json:"questions"`
	Runs      []runItem      `json:"runs"`
}

type questionItem struct {
	ID      int      `json:"id"`
	Title   string   `json:"title"`
	Options []string `json:"options"`
}

type runItem struct {
	ID       int    `json:"id"`
	Started  string `json:"started"`
	Answered int    `json:"answered"`
	Finished bool   `json:"finished"`
}

func newListCmd(flags *globalFlags) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the questions and runs of a survey",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := survey.Load(flags.file)
			if err != nil {
				return err
			}
			l := newListing(s)
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), l)
			}

			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "QUESTION\tTITLE\tOPTIONS")
			for _, q := range l.Questions {
				fmt.Fprintf(w, "%d\t%s\t%d\n", q.ID, q.Title, len(q.Options))
			}
			fmt.Fprintln(w)
			fmt.Fprintln(w, "RUN\tSTARTED\tANSWERED\tFINISHED")
			for _, r := range l.Runs {
				fmt.Fprintf(w, "%d\t%s\t%d/%d\t%t\n", r.ID, r.Started, r.Answered, len(l.Questions), r.Finished)
			}
			return w.Flush()
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print as JSON")
	return cmd
}

func newListing(s *survey.Survey) listing {
	l := listing{Questions: []questionItem{}, Runs: []runItem{}}
	for _, q := range s.Questions {
		l.Questions = append(l.Questions, questionItem{ID: q.ID, Title: q.Title(), Options: q.Options})
	}
	for _, r := range s.Runs {
		l.Runs = append(l.Runs, runItem{
			ID:       r.ID,
			Started:  r.Started.Format(survey.TimeLayout),
			Answered: len(r.Answers),
			Finished: s.IsRunFinished(r),
		})
	}
	return l
}
