package cli

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/resume"
	"github.com/spf13/cobra"
)

func buildCommand(f *feedback) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "build [file]",
		Short: "Build HTML, PDF, Markdown, TXT or Word CVs offline",
		Long:  "Build all configured CVs or select one with --name. An optional file replaces the source for every build. Without config or with --template or --format, build once as <source>-<template>.<format>. Text templates (unicode, ascii) default to TXT only. HTML and Markdown templates default to HTML plus PDF when Chromium is installed. Use --format html for HTML only or --template modern-docx --format docx for Word.",
		Args:  cobra.MaximumNArgs(1),
		RunE:  f.runBuild,
	}
	cmd.AddCommand(listBuildsCommand(f), addBuildCommand(f))
	cmd.Flags().String("format", "", "Comma-separated output formats (md, txt, html, pdf, docx)")
	cmd.Flags().String("template", "", "Template name")
	cmd.Flags().String("name", "", "Run one configured build")
	cmd.MarkFlagsMutuallyExclusive("name", "template")
	cmd.MarkFlagsMutuallyExclusive("name", "format")
	return cmd
}

func sourceWorkspace(cmd *cobra.Command, args []string) (config.Workspace, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return config.Workspace{}, err
	}
	file, _ := cmd.Flags().GetString("config")
	overrides := map[string]string{}
	if cmd.Flags().Changed("template") {
		overrides["templates.default"], _ = cmd.Flags().GetString("template")
	}
	if len(args) == 1 {
		if strings.TrimSpace(args[0]) == "" {
			return config.Workspace{}, errors.New("expected a file path")
		}
		overrides["resume.default"] = args[0]
	}
	return config.Load(cwd, file, overrides)
}

func loadBuild(cmd *cobra.Command, args []string) (config.Workspace, map[string]any, error) {
	w, err := sourceWorkspace(cmd, args)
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

func (f *feedback) runBuild(cmd *cobra.Command, args []string) error {
	w, doc, err := loadBuild(cmd, args)
	if err != nil {
		return err
	}
	builds, err := selectBuilds(cmd, w)
	if err != nil {
		return err
	}
	results, err := planBuilds(w, builds, (len(builds) == 0 || builds[0].Formats == nil) && chromium.Available())
	if err != nil {
		return err
	}
	if err := prepareBuilds(cmd.Context(), w, doc, results, true); err != nil {
		return err
	}
	for _, r := range results {
		for _, file := range r.files {
			if err := writeOutput(file.path, file.data); err != nil {
				return r.problem(err)
			}
		}
	}
	if f.level == slog.LevelError {
		return nil
	}
	for _, r := range results {
		f.separate()
		f.reportBuild(cmd, w, r)
	}
	r := results[len(results)-1]
	f.tip(f.buildTips(r.auto, slices.Contains(r.Formats, "pdf"), r.page.Type, args)...)
	return nil
}

func (f *feedback) reportBuild(cmd *cobra.Command, w config.Workspace, r buildResult) {
	files, page, elapsed := r.files, r.page, r.elapsed
	var names []string
	for _, file := range files {
		cmd.Println(file.path)
		names = append(names, filepath.Base(file.path))
	}
	choice := strings.Join(r.Formats, ", ")
	auto := r.auto
	pdf := slices.Contains(r.Formats, "pdf")
	if auto {
		choice += " (automatic)"
		if !pdf && page.Type != "txt" {
			choice += " — Chromium unavailable"
		}
	}
	rows := [][2]string{
		{"Configuration", configLabel(w)}, {"CV", w.Resume.Default},
		{"Template", r.Template + " (" + page.TemplateSource + ")"},
		{"Formats", choice}, {"Output", w.Output.Directory}, {}, {"Written", strings.Join(names, ", ")},
	}
	if r.Name != "" {
		rows = append([][2]string{{"Build", r.Name}}, rows...)
	}
	if f.level == slog.LevelDebug {
		rows = append(rows, [2]string{"Render time", elapsed.String()})
		if page.TemplatePath == "" && page.Type != "txt" {
			rows = append(rows, [2]string{"Built-in", r.Template + "/index." + page.Type})
		}
		for _, path := range page.LocalFiles {
			rows = append(rows, [2]string{"Local file", path})
		}
		if page.EmbeddedFiles > 0 {
			rows = append(rows, [2]string{"Embedded assets", fmt.Sprint(page.EmbeddedFiles)})
		}
		if pdf {
			rows = append(rows, [2]string{"Chromium", chromium.Version})
		} else if info, err := os.Stat(filepath.Join(w.Output.Directory, r.Stem(w.Resume.Default)+".pdf")); err == nil && info.Mode().IsRegular() {
			rows = append(rows, [2]string{"Unchanged", "Existing " + r.Stem(w.Resume.Default) + ".pdf may be out of date"})
		}
	}
	f.block("Your CV is ready!", rows...)

}

func (f *feedback) buildTips(auto, pdf bool, kind string, args []string) []string {
	if auto && !pdf && kind != "txt" {
		return []string{f.commandTip("Enable PDF output with ", "setup")}
	}
	tips := []string{f.commandTip("Explore templates with ", "template list")}
	if kind == "txt" {
		return append(tips, "Export text and HTML together with --format txt,html.")
	}
	if kind == "docx" {
		return append(tips, f.commandTip("Copy a Word template with ", "template init custom --from modern-docx"))
	}
	if kind == "md" {
		return append(tips, "Export Markdown with --format md.")
	}
	return append(tips, f.sourceTip("Export a static site with ", "site --output website", args))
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
