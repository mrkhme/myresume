package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
	"github.com/mrkhme/myresume/internal/resume"
	"github.com/spf13/cobra"
)

func buildCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "build [file]",
		Short: "Build an HTML, PDF or Markdown CV offline",
		Long:  "Build a YAML or JSON CV using output.formats. HTML templates support index.html and resume.pdf. Markdown templates such as modern-md also support resume.md. Run myresume setup before PDF export or use --format html for HTML only.",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runBuild,
	}
	cmd.Flags().String("format", "", "Comma-separated output formats (md, html, pdf)")
	cmd.Flags().String("template", "", "Template name")
	return cmd
}

func loadBuild(cmd *cobra.Command, args []string) (config.Workspace, map[string]any, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return config.Workspace{}, nil, err
	}
	file, _ := cmd.Flags().GetString("config")
	overrides := map[string]string{}
	for flag, key := range map[string]string{"template": "templates.default", "format": "output.formats"} {
		if cmd.Flags().Changed(flag) {
			overrides[key], _ = cmd.Flags().GetString(flag)
		}
	}
	if len(args) == 1 {
		if strings.TrimSpace(args[0]) == "" {
			return config.Workspace{}, nil, errors.New("expected a file path")
		}
		overrides["resume.default"] = args[0]
	}
	w, err := config.Load(cwd, file, overrides)
	if err != nil {
		return config.Workspace{}, nil, err
	}
	source := w.Resume.Default
	doc, err := resume.Load(source)
	if err != nil {
		return config.Workspace{}, nil, err
	}
	if err = resume.Validate(doc); err != nil {
		return config.Workspace{}, nil, fmt.Errorf("%s: %w", source, err)
	}
	return w, doc, nil
}

func runBuild(cmd *cobra.Command, args []string) error {
	w, doc, err := loadBuild(cmd, args)
	if err != nil {
		return err
	}
	source := w.Resume.Default
	file, _ := cmd.Flags().GetString("config")
	wantPDF := slices.Contains(w.Output.Formats, "pdf")
	page, err := render.PrepareBuild(w.Templates.Default, w.Templates.Directory, source, doc, w.Output.Formats)
	if err != nil {
		return err
	}
	type output struct {
		path string
		data []byte
	}
	var files []output
	if slices.Contains(w.Output.Formats, "md") {
		files = append(files, output{filepath.Join(w.Output.Directory, "resume.md"), page.Markdown})
	}
	if slices.Contains(w.Output.Formats, "html") {
		files = append(files, output{filepath.Join(w.Output.Directory, "index.html"), page.HTML})
	}
	if wantPDF {
		pdf, err := chromium.PDF(cmd.Context(), page.Print)
		if err != nil {
			return err
		}
		files = append(files, output{filepath.Join(w.Output.Directory, "resume.pdf"), pdf})
	}
	if file == "" {
		file = "config.yaml"
	}
	inputs := append([]string{source, file}, page.Dependencies...)
	for _, f := range files {
		if err := checkOutput(f.path, inputs...); err != nil {
			return err
		}
	}
	for _, f := range files {
		if err := writeOutput(f.path, f.data); err != nil {
			return err
		}
	}
	if quiet, _ := cmd.Flags().GetBool("quiet"); !quiet {
		for _, f := range files {
			cmd.Println(f.path)
		}
	}
	return nil
}

func checkOutput(target string, inputs ...string) error {
	info, err := os.Stat(target)
	if err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s: expected a regular file", target)
		}
		for _, input := range inputs {
			if input == "" {
				continue
			}
			src, err := os.Stat(input)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			if err == nil && os.SameFile(info, src) {
				return fmt.Errorf("output would overwrite input %s", input)
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Stage beside the destination so a failed write cannot truncate a previous build.
func writeOutput(target string, data []byte) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".myresume-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), target)
}
