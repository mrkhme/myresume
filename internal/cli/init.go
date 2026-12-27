package cli

import (
	"fmt"
	"strings"

	"github.com/mrkhme/myresume/internal/workspace"
	"github.com/spf13/cobra"
)

func initCommand() *cobra.Command {
	var example bool
	cmd := &cobra.Command{
		Use:     "init <directory>",
		Short:   "Create a CV workspace without replacing existing files",
		Example: "  myresume init ./my-cv\n  myresume init .\n  myresume init ./demo --example",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
				return fmt.Errorf("expected exactly one directory. Usage: %s", cmd.UseLine())
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := workspace.Init(args[0], example); err != nil {
				return err
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Workspace ready: %s\n", args[0])
			return err
		},
	}
	cmd.Flags().BoolVar(&example, "example", false, "Use fictional data when creating a new master CV")
	return cmd
}
