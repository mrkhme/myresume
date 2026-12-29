package cli

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
	"github.com/spf13/cobra"
)

func configuredWorkspace(cmd *cobra.Command) (config.Workspace, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return config.Workspace{}, err
	}
	file, _ := cmd.Flags().GetString("config")
	if file == "" {
		file = "config.yaml"
	}
	return config.Load(cwd, file, nil)
}

func listBuildsCommand(f *feedback) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List configured builds and output filenames without extensions",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			w, err := configuredWorkspace(cmd)
			if err != nil {
				return err
			}
			out := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(out, "NAME\tTEMPLATE\tFORMATS\tFILENAME")
			for _, b := range w.Builds {
				fmt.Fprintf(out, "%s\t%s\t%s\t%s\n", b.Name, b.Template, strings.Join(b.Formats, ","), b.Stem(w.Resume.Default))
			}
			if err := out.Flush(); err != nil {
				return err
			}
			f.tip(f.buildListTips(w.Builds)...)
			return nil
		},
	}
}

func (f *feedback) buildListTips(builds []config.Build) []string {
	if len(builds) == 0 {
		return []string{
			f.commandTip("Run ", "build add --help"),
			f.commandTip("Explore templates with ", "template list"),
		}
	}
	tips := []string{f.commandTip("Run all builds with ", "build")}
	for _, b := range builds {
		tips = append(tips, f.commandTip("Run ", "build --name %s", b.Name))
	}
	return tips
}

func addBuildCommand(f *feedback) *cobra.Command {
	var b config.Build
	cmd := &cobra.Command{
		Use:     "add <name> --template <template> --format <formats>",
		Short:   "Append a build to an existing workspace configuration",
		Example: "  myresume build add tekst --template modern-md --format md\n  myresume build list\n  myresume build --name tekst",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			w, err := configuredWorkspace(cmd)
			if err != nil {
				return err
			}
			b.Name = args[0]
			b.Formats = parseFormats(cmd)
			if cmd.Flags().Changed("filename") && b.Filename == "" {
				return fmt.Errorf("expected a non-empty --filename")
			}
			results, err := planBuilds(w, append(w.Builds, b), false)
			if err != nil {
				return err
			}
			if err := render.CheckFormats(b.Template, w.Templates.Directory, b.Formats); err != nil {
				return err
			}
			for _, file := range results[len(results)-1].files {
				if err := checkOutput(file.path, w.ConfigFile, w.Resume.Default); err != nil {
					return err
				}
			}
			if err := w.AddBuild(b); err != nil {
				return err
			}
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), f.symbol("✓")+"Added build:", b.Name); err != nil {
				return err
			}
			f.tip(f.commandTip("Run ", "build --name %s", b.Name))
			return nil
		},
	}
	cmd.Flags().StringVar(&b.Template, "template", "", "Template name")
	cmd.Flags().String("format", "", "Comma-separated output formats (md, txt, html, pdf, docx)")
	cmd.Flags().StringVar(&b.Filename, "filename", "", "Output filename without extension")
	cmd.MarkFlagRequired("template")
	cmd.MarkFlagRequired("format")
	return cmd
}
