package cli

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/workspace"
	"github.com/spf13/cobra"
)

func initCommand() *cobra.Command {
	var setup bool
	cmd := &cobra.Command{
		Use:     "init <directory>",
		Short:   "Create a CV workspace without replacing existing files",
		Long:    "Create resume.yaml and config.yaml without replacing existing files. When both are new, preview John Doe in resume.html and, if Chromium is installed, resume.pdf. Run myresume build to refresh the preview.",
		Example: "  myresume init ./my-cv\n  myresume init .\n  myresume init ./demo --setup",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
				return fmt.Errorf("expected exactly one directory. Usage: %s", cmd.UseLine())
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			var install func() error
			if setup {
				install = func() error { return chromium.Setup(cmd.Context()) }
			}
			preview := func() (map[string][]byte, error) {
				return initialPreview(cmd.Context(), args[0])
			}
			if err := workspace.Init(args[0], install, preview); err != nil {
				return err
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Workspace ready: %s\n", args[0])
			return err
		},
	}
	cmd.Flags().BoolVar(&setup, "setup", false, "Install or verify Chromium before creating the workspace")
	return cmd
}

func initialPreview(ctx context.Context, target string) (map[string][]byte, error) {
	w := config.Defaults(target)
	doc, err := loadDocument(w.Resume.Default)
	if err != nil {
		return nil, err
	}
	files, _, err := prepareBuild(ctx, w, doc)
	if err != nil {
		return nil, err
	}
	preview := make(map[string][]byte, len(files))
	for _, f := range files {
		preview[filepath.Base(f.path)] = f.data
	}
	return preview, nil
}
