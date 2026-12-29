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

func templateCommand(f *feedback) *cobra.Command {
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
			if err := out.Flush(); err != nil {
				return err
			}
			f.tip(f.templateListTips(list)...)
			return nil
		},
	})
	var flat bool
	var kind, from string
	create := &cobra.Command{
		Use:   "init <name>",
		Short: "Create a minimal CV template or copy a built-in template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := templateDirectory(cmd)
			if err != nil {
				return err
			}
			if cmd.Flags().Changed("from") {
				err = render.InitFrom(dir, args[0], from, flat)
			} else {
				err = render.Init(dir, args[0], kind, flat)
			}
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), f.symbol("✓")+"Created template:", filepath.Join(dir, args[0]))
			if err == nil {
				command := "build --template %s"
				if kind == "docx" || from == "modern-docx" || from == "classic-docx" {
					command += " --format docx"
				}
				f.tip(f.commandTip("Try ", command, args[0]))
			}
			return err
		},
	}
	create.Flags().StringVar(&kind, "type", "html", "Minimal template type (html with style.css, md or docx)")
	create.Flags().StringVar(&from, "from", "", "Copy a built-in template (modern, modern-md, modern-docx or classic-docx) without --type")
	create.MarkFlagsMutuallyExclusive("from", "type")
	create.Flags().BoolVar(&flat, "flat", false, "Inline components in index.html or index.md (no effect for docx)")
	cmd.AddCommand(create)
	return cmd
}

func (f *feedback) templateListTips(list []render.Info) []string {
	var tips []string
	for _, t := range list {
		tips = append(tips, f.commandTip("Try ", "build --template %s --format %s", t.Name, t.Type))
	}
	return tips
}
