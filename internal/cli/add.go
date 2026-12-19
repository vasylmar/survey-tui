package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/vasylmar/survey-tui/internal/survey"
)

func newAddCmd(flags *globalFlags) *cobra.Command {
	var (
		title    string
		body     string
		bodyFile string
		options  []string
		asJSON   bool
	)
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Append a question to a survey",
		Long: `Appends a question and prints its id. Creates the survey file when it
does not exist.

The body is markdown: text, lists, code blocks. Pass it with --body, or with
--body-file (use - for stdin) when it is long. --title adds a "## title"
heading above the body.`,
		Example: `  survey add --title "Error handling" --option "Wrap" --option "Return as is"
  cat question.md | survey -f other.md add --body-file - --option yes --option no`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path := flags.file
			text, err := readBody(cmd.InOrStdin(), body, bodyFile)
			if err != nil {
				return err
			}
			if title != "" {
				text = "## " + title + "\n\n" + text
			}

			s, err := survey.LoadOrCreate(path)
			if err != nil {
				return err
			}
			q, err := s.AddQuestion(text, options)
			if err != nil {
				return err
			}
			if err := survey.Save(path, s); err != nil {
				return err
			}

			if asJSON {
				return writeJSON(cmd.OutOrStdout(), map[string]int{"id": q.ID})
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), q.ID)
			return err
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "question title, rendered as a heading")
	cmd.Flags().StringVar(&body, "body", "", "question body in markdown")
	cmd.Flags().StringVar(&bodyFile, "body-file", "", "read the body from a file, - for stdin")
	cmd.Flags().StringArrayVar(&options, "option", nil, "answer option, repeat for each option")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the result as JSON")
	cmd.MarkFlagsMutuallyExclusive("body", "body-file")
	_ = cmd.MarkFlagRequired("option")
	return cmd
}

func readBody(stdin io.Reader, body, file string) (string, error) {
	var (
		data []byte
		err  error
	)
	switch file {
	case "":
		return body, nil
	case "-":
		data, err = io.ReadAll(stdin)
	default:
		data, err = os.ReadFile(file)
	}
	return string(data), err
}
