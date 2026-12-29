package cli

import (
	"github.com/mrkhme/myresume/internal/editor"
	"github.com/spf13/cobra"
)

func editCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "edit [file]",
		Short: "Edit a YAML CV with a live HTML preview in a desktop window",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			w, err := sourceWorkspace(cmd, args)
			if err != nil {
				return err
			}
			return editor.Run(w.Resume.Default, w.Templates.Default, w.Templates.Directory)
		},
	}
	cmd.Flags().String("template", "", "HTML template name")
	return cmd
}
