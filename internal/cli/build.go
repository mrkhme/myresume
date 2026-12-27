package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
	"github.com/mrkhme/myresume/internal/resume"
	"github.com/spf13/cobra"
)

func buildCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "build [file]",
		Short: "Build an HTML CV offline",
		Long:  "Build HTML only, ignoring output.formats. Replace index.html in the output directory.",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runBuild,
	}
}

func runBuild(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	file, _ := cmd.Flags().GetString("config")
	overrides := map[string]string{}
	if len(args) == 1 {
		if strings.TrimSpace(args[0]) == "" {
			return errors.New("expected a file path")
		}
		overrides["resume.default"] = args[0]
	}
	w, err := config.Load(cwd, file, overrides)
	if err != nil {
		return err
	}
	source := w.Resume.Default
	doc, err := resume.Load(source)
	if err != nil {
		return err
	}
	if err = resume.Validate(doc); err != nil {
		return fmt.Errorf("%s: %w", source, err)
	}
	page, err := render.PrepareHTML(w.Templates.Default, w.Templates.Directory, source, doc)
	if err != nil {
		return err
	}
	target := filepath.Join(w.Output.Directory, "index.html")
	if file == "" {
		file = "config.yaml"
	}
	if err = writeOutput(target, page.HTML, append([]string{file}, page.Dependencies...)...); err != nil {
		return err
	}
	if quiet, _ := cmd.Flags().GetBool("quiet"); !quiet {
		cmd.Println(target)
	}
	return nil
}

// Stage beside the destination so a failed write cannot truncate a previous build.
func writeOutput(target string, data []byte, inputs ...string) error {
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
