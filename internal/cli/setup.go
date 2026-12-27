package cli

import (
	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/spf13/cobra"
)

func setupCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "setup",
		Short: "Install or verify the pinned Chromium PDF renderer",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := chromium.Setup(cmd.Context()); err != nil {
				return err
			}
			if quiet, _ := cmd.Flags().GetBool("quiet"); !quiet {
				cmd.Printf("Chromium %s ready\n", chromium.Version)
			}
			return nil
		},
	}
}
