package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
	"github.com/spf13/cobra"
)

func templateDirectory(cmd *cobra.Command) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	file, _ := cmd.Flags().GetString("config")
	w, err := config.Load(cwd, file, nil)
	return w.Templates.Directory, err
}

func templateCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "template", Short: "List and create CV templates", Args: cobra.NoArgs}
	cmd.AddCommand(&cobra.Command{
		Use: "list", Short: "List effective templates, types, versions and sources", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := templateDirectory(cmd)
			if err != nil {
				return err
			}
			list, err := render.List(dir)
			if err != nil {
				return err
			}
			out := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(out, "NAME\tTYPE\tVERSION\tSOURCE")
			for _, t := range list {
				fmt.Fprintf(out, "%s\t%s\t%s\t%s\n", t.Name, t.Type, t.Version, t.Source)
			}
			return out.Flush()
		},
	})
	var flat bool
	var kind string
	create := &cobra.Command{
		Use:   "init <name>",
		Short: "Create a minimal HTML or Markdown CV template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := templateDirectory(cmd)
			if err != nil {
				return err
			}
			if err := render.Init(dir, args[0], kind, flat); err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), "Created template:", filepath.Join(dir, args[0]))
			return err
		},
	}
	create.Flags().StringVar(&kind, "type", "html", "Template type (html with style.css, or md)")
	create.Flags().BoolVar(&flat, "flat", false, "Inline components in index.html or index.md")
	cmd.AddCommand(create)
	return cmd
}
