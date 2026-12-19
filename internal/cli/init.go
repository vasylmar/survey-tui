package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/spf13/cobra"

	"github.com/vasylmar/survey-tui/internal/survey"
)

func newInitCmd(flags *globalFlags) *cobra.Command {
	var (
		maxOptions int
		force      bool
	)
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create an empty survey file with custom settings",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path := flags.file
			if !force {
				if _, err := os.Stat(path); err == nil {
					return fmt.Errorf("%s already exists, use --force to replace it", path)
				} else if !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
			if maxOptions < 0 {
				return errors.New("--max-options must be 0 (no limit) or more")
			}
			return survey.Save(path, survey.New(maxOptions))
		},
	}
	cmd.Flags().IntVar(&maxOptions, "max-options", survey.DefaultMaxOptions, "most options a question may have, 0 for no limit")
	cmd.Flags().BoolVar(&force, "force", false, "replace an existing file")
	return cmd
}
