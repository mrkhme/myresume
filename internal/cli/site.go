package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/mrkhme/myresume/internal/render"
	"github.com/spf13/cobra"
)

func siteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "site [file] --output <directory>",
		Short: "Export a static CV website with local assets to a new directory",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runSite,
	}
	cmd.Flags().String("template", "", "Template name")
	cmd.Flags().String("output", "", "New directory for the website")
	return cmd
}

func runSite(cmd *cobra.Command, args []string) error {
	dest, _ := cmd.Flags().GetString("output")
	if strings.TrimSpace(dest) == "" {
		return errors.New("expected --output with a new directory")
	}
	w, doc, err := loadBuild(cmd, args)
	if err != nil {
		return err
	}
	page, err := render.PrepareSite(w.Templates.Default, w.Templates.Directory, w.Resume.Default, doc)
	if err != nil {
		return err
	}
	dest = filepath.Clean(dest)
	if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
		return err
	}
	if err := os.Mkdir(dest, 0700); err != nil {
		return err
	}
	// Only remove files written by this invocation if an output fails.
	var written []string
	index := filepath.Join(dest, "index.html")
	defer func() {
		if err != nil {
			for _, path := range written {
				os.Remove(path)
			}
			os.Remove(filepath.Join(dest, "assets"))
			os.Remove(dest)
		}
	}()
	for name, data := range page.Assets {
		path := filepath.Join(dest, name)
		if err = writeOutput(path, data); err != nil {
			return err
		}
		written = append(written, path)
	}
	if err = writeOutput(index, page.HTML); err != nil {
		return err
	}
	if quiet, _ := cmd.Flags().GetBool("quiet"); !quiet {
		cmd.Println(index)
	}
	return nil
}
