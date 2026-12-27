package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
	"github.com/spf13/cobra"
)

func doctorCommand(build BuildInfo) *cobra.Command {
	return &cobra.Command{
		Use:     "doctor",
		Short:   "Check the default build offline",
		Long:    "Check the configuration, default CV, template, output formats and managed Chromium installation offline. This does not write files, install software, start a browser or server, or test PDF rendering. Missing Chromium blocks only explicit PDF output. The report stays visible with --quiet.",
		Example: "  myresume doctor\n  myresume doctor -c demo/config.yaml",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			file, _ := cmd.Flags().GetString("config")
			return runDoctor(cmd.OutOrStdout(), file, build.Version, chromium.Available())
		},
	}
}

func runDoctor(out io.Writer, file, version string, available bool) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	cv, template, formats := "Skipped", "Skipped", "Skipped"
	browser := "Installed (" + chromium.Version + ")"
	w, err := config.Load(cwd, file, nil)
	settings := configLabel(w)
	if err != nil {
		if file == "" {
			file = "config.yaml"
		}
		settings = "Failed: " + file
		// Keep file errors, but parser diagnostics may include the original source line.
		if _, ok := errors.AsType[*os.PathError](err); !ok {
			err = fmt.Errorf("check configuration %s and MYRESUME environment settings", file)
		}
	} else {
		selected := buildFormats(w.Output.Formats, available)
		formats = strings.Join(selected, ", ")
		var doc map[string]any
		doc, err = loadDocument(w.Resume.Default)
		if err != nil {
			cv = "Failed: " + w.Resume.Default
		} else {
			cv = "Valid: " + w.Resume.Default
			template = "OK: " + w.Templates.Default
			_, err = render.PrepareBuild(w.Templates.Default, w.Templates.Directory, w.Resume.Default, doc, selected)
			if err != nil {
				template = "Failed: " + w.Templates.Default
			}
		}
	}
	if !available {
		const advice = "PDF unavailable. Run myresume setup"
		switch {
		case slices.Contains(w.Output.Formats, "pdf"):
			browser = "Failed: " + advice
			if err == nil {
				err = errors.New(advice)
			}
		case w.Output.Formats == nil:
			browser = "Warning: " + advice
		default:
			browser = advice
		}
	}
	writeBlock(out, "Default build check",
		[2]string{"Version", version},
		[2]string{"Configuration", settings},
		[2]string{"CV", cv},
		[2]string{"Template", template},
		[2]string{"Formats", formats},
		[2]string{"Chromium", browser})
	return err
}
