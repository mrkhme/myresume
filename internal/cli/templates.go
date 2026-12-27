package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
	"github.com/spf13/cobra"
)

func templatesCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "templates", Short: "Inspect CV templates", Args: cobra.NoArgs}
	cmd.AddCommand(&cobra.Command{
		Use: "list", Short: "List effective templates, versions and sources", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			file, _ := cmd.Flags().GetString("config")
			w, err := config.Load(cwd, file, nil)
			if err != nil {
				return err
			}
			list, err := render.List(w.Templates.Directory)
			if err != nil {
				return err
			}
			out := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(out, "NAME\tVERSION\tSOURCE")
			for _, t := range list {
				fmt.Fprintf(out, "%s\t%s\t%s\n", t.Name, t.Version, t.Source)
			}
			return out.Flush()
		},
	})
	return cmd
}
