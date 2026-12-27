package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
	"github.com/mrkhme/myresume/internal/resume"
	"github.com/spf13/cobra"
)

func buildCommand(f *feedback) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "build [file]",
		Short: "Build an HTML, PDF or Markdown CV offline",
		Long:  "Build a YAML or JSON CV as resume.html and, when Chromium is installed, resume.pdf. Run myresume setup to install Chromium. Set output.formats or use --format to select files explicitly, for example --format html for HTML only. Markdown templates such as modern-md also support resume.md.",
		Args:  cobra.MaximumNArgs(1),
		RunE:  f.runBuild,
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
	doc, err := loadDocument(w.Resume.Default)
	return w, doc, err
}

func loadDocument(source string) (map[string]any, error) {
	doc, err := resume.Load(source)
	if err != nil {
		return nil, err
	}
	if err = resume.Validate(doc); err != nil {
		return nil, fmt.Errorf("%s: %w", source, err)
	}
	return doc, nil
}

type output struct {
	path string
	data []byte
}

func buildFormats(configured []string, available bool) []string {
	if configured != nil {
		return configured
	}
	if available {
		return []string{"html", "pdf"}
	}
	return []string{"html"}
}

func prepareBuild(ctx context.Context, w config.Workspace, doc map[string]any) ([]output, render.Snapshot, error) {
	formats := buildFormats(w.Output.Formats, w.Output.Formats == nil && chromium.Available())
	page, err := render.PrepareBuild(w.Templates.Default, w.Templates.Directory, w.Resume.Default, doc, formats)
	if err != nil {
		return nil, page, err
	}
	var files []output
	if slices.Contains(formats, "md") {
		files = append(files, output{filepath.Join(w.Output.Directory, "resume.md"), page.Markdown})
	}
	if slices.Contains(formats, "html") {
		files = append(files, output{filepath.Join(w.Output.Directory, "resume.html"), page.HTML})
	}
	if slices.Contains(formats, "pdf") {
		pdf, err := chromium.PDF(ctx, page.Print)
		if err != nil {
			return nil, page, err
		}
		files = append(files, output{filepath.Join(w.Output.Directory, "resume.pdf"), pdf})
	}
	return files, page, nil
}

func (f *feedback) runBuild(cmd *cobra.Command, args []string) error {
	w, doc, err := loadBuild(cmd, args)
	if err != nil {
		return err
	}
	start := time.Now()
	files, page, err := prepareBuild(cmd.Context(), w, doc)
	elapsed := time.Since(start)
	if err != nil {
		return err
	}
	inputs := append([]string{w.ConfigFile}, page.Dependencies...)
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
	if f.level == slog.LevelError {
		return nil
	}
	var names, formats []string
	for _, file := range files {
		cmd.Println(file.path)
		names = append(names, filepath.Base(file.path))
		formats = append(formats, strings.TrimPrefix(filepath.Ext(file.path), "."))
	}
	choice := strings.Join(formats, ", ")
	auto := w.Output.Formats == nil
	pdf := slices.Contains(formats, "pdf")
	if auto {
		choice += " (automatic)"
		if !pdf {
			choice += " — Chromium unavailable"
		}
	}
	rows := [][2]string{
		{"Configuration", configLabel(w)}, {"CV", w.Resume.Default},
		{"Template", w.Templates.Default + " (" + page.TemplateSource + ")"},
		{"Formats", choice}, {"Output", w.Output.Directory}, {"Written", strings.Join(names, ", ")},
	}
	if f.level == slog.LevelDebug {
		rows = append(rows, [2]string{"Render time", elapsed.String()})
		if page.TemplatePath == "" {
			rows = append(rows, [2]string{"Built-in", w.Templates.Default + "/index." + page.Type})
		}
		for _, path := range page.LocalFiles {
			rows = append(rows, [2]string{"Local file", path})
		}
		if page.EmbeddedFiles > 0 {
			rows = append(rows, [2]string{"Embedded assets", fmt.Sprint(page.EmbeddedFiles)})
		}
		if pdf {
			rows = append(rows, [2]string{"Chromium", chromium.Version})
		} else if info, err := os.Stat(filepath.Join(w.Output.Directory, "resume.pdf")); err == nil && info.Mode().IsRegular() {
			rows = append(rows, [2]string{"Unchanged", "Existing resume.pdf may be out of date"})
		}
	}
	f.block("Your CV is ready!", rows...)
	f.tip(buildTips(auto, pdf, page.Type)...)
	return nil
}

func buildTips(auto, pdf bool, kind string) []string {
	if auto && !pdf {
		return []string{"Run myresume setup to enable PDF output."}
	}
	tips := []string{"Explore templates with myresume template list."}
	if kind == "md" {
		return append(tips, "Export Markdown with --format md.")
	}
	return append(tips, "Export a static site with myresume site --output website.")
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
