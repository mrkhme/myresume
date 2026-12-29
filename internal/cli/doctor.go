package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/config"
	"github.com/spf13/cobra"
)

func doctorCommand(build BuildInfo) *cobra.Command {
	return &cobra.Command{
		Use:     "doctor",
		Short:   "Check all configured builds offline",
		Long:    "Check the configuration, default CV, templates, output paths, formats and managed Chromium installation offline. This does not write files, install software, start a browser or server, or test PDF rendering. Missing Chromium blocks only explicit PDF output. The report stays visible with --quiet.",
		Example: "  myresume doctor\n  myresume doctor -c demo/config.yaml",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			file, _ := cmd.Flags().GetString("config")
			return runDoctor(cmd.OutOrStdout(), file, build.Version, chromium.Available())
		},
	}
}

func runDoctor(out io.Writer, file, version string, available bool) error {
	failed := func(value string) string {
		return diagnostic(out, red, "", "Failed: "+value)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	cv := "Skipped"
	var doc map[string]any
	var results []buildResult
	browser := "Installed (" + chromium.Version + ")"
	w, err := config.Load(cwd, file, nil)
	settings := configLabel(w)
	if err != nil {
		file = cmp.Or(file, w.ConfigFile, "config.yaml")
		settings = failed(file)
		// Keep file errors, but parser diagnostics may include the original source line.
		if _, ok := errors.AsType[*os.PathError](err); !ok {
			err = fmt.Errorf("check configuration %s and MYRESUME environment settings", file)
		}
	} else {
		var planErr error
		results, planErr = planBuilds(w, w.Builds, available)
		doc, err = loadDocument(w.Resume.Default)
		if err != nil {
			cv = failed(w.Resume.Default)
		} else {
			cv = "Valid: " + w.Resume.Default
			if planErr == nil {
				err = prepareBuilds(context.Background(), w, doc, results, false)
			}
		}
		err = errors.Join(planErr, err)
	}
	rows := [][2]string{{"Version", version}, {"Configuration", settings}, {"CV", cv}}
	if len(results) == 0 {
		rows = append(rows, [2]string{"Template", "Skipped"}, [2]string{"Formats", "Skipped"})
	}
	if !available {
		const advice = "PDF unavailable. Run myresume setup"
		browser = advice
		if len(results) > 0 && !slices.ContainsFunc(results, func(r buildResult) bool { return r.page.Type != "txt" }) {
			browser = "Not installed"
		} else if len(w.Builds) == 0 {
			browser = diagnostic(out, yellow, "⚠", "Warning: "+advice)
		}
		for _, b := range w.Builds {
			if slices.Contains(b.Formats, "pdf") {
				browser = failed(advice)
				if err == nil {
					err = fmt.Errorf("build %q: %s", b.Name, advice)
				}
				break
			}
		}
	}
	for _, r := range results {
		rows = append(rows, [2]string{})
		if r.Name != "" {
			rows = append(rows, [2]string{"Build", r.Name})
		}
		template := "OK: " + r.Template
		if doc == nil {
			template = "Skipped"
		} else if r.err != nil {
			template = failed(r.Template)
		}
		rows = append(rows, [2]string{"Template", template}, [2]string{"Formats", strings.Join(r.Formats, ", ")})
		for _, f := range r.files {
			rows = append(rows, [2]string{"Target", f.path})
		}
	}
	rows = append(rows, [2]string{}, [2]string{"Chromium", browser})
	writeBlock(out, "Default build check", rows...)
	return err
}
