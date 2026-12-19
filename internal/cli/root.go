package cli

import (
	"encoding/json"
	"io"
	"time"

	"github.com/spf13/cobra"

	"github.com/vasylmar/survey-tui/internal/tui"
)

const DefaultFile = "survey.md"

type globalFlags struct {
	file string
}

func NewRoot(now func() time.Time) *cobra.Command {
	flags := &globalFlags{}
	root := &cobra.Command{
		Use:   "survey",
		Short: "Answer markdown surveys in the terminal",
		Long: `survey opens the survey file in the TUI, creating it when it does not
exist. Answers are saved into the same file.

The subcommands are for agents: they write questions and read results
without the TUI.`,
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return tui.Run(flags.file, now())
		},
	}
	root.PersistentFlags().StringVarP(&flags.file, "file", "f", DefaultFile, "survey file")
	root.AddCommand(
		newInitCmd(flags),
		newAddCmd(flags),
		newListCmd(flags),
		newExportCmd(flags),
		newValidateCmd(flags),
	)
	return root
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
