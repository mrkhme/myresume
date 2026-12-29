package cli

import (
	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/spf13/cobra"
)

func setupCommand(f *feedback) *cobra.Command {
	return &cobra.Command{
		Use:   "setup",
		Short: "Install or verify the pinned Chromium PDF renderer",
		Long:  "Install Chromium for this user or verify an existing installation. Run myresume build afterwards to generate a PDF, or use myresume init [directory] --setup for a new workspace.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := chromium.Setup(cmd.Context()); err != nil {
				return err
			}
			if quiet, _ := cmd.Flags().GetBool("quiet"); !quiet {
				cmd.Printf("%sChromium %s ready\n", f.symbol("✓"), chromium.Version)
				f.tip(f.commandTip("Build a PDF with ", "build --format pdf"))
			}
			return nil
		},
	}
}
