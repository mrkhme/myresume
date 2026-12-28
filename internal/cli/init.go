package cli

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/workspace"
	"github.com/spf13/cobra"
)

func initCommand(f *feedback) *cobra.Command {
	var setup bool
	cmd := &cobra.Command{
		Use:     "init <directory>",
		Short:   "Create a CV workspace without replacing existing files",
		Long:    "Create resume.yaml and config.yaml without replacing existing files. When both are new, preview John Doe in resume-modern.html and, if Chromium is installed, resume-modern.pdf. Run myresume build to refresh the preview.",
		Example: "  myresume init ./my-cv\n  myresume init .\n  myresume init ./demo --setup",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
				return fmt.Errorf("expected exactly one directory. Usage: %s", cmd.UseLine())
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			var available bool
			install := func() (bool, error) {
				if setup {
					if err := chromium.Setup(cmd.Context()); err != nil {
						return false, err
					}
				}
				available = chromium.Available()
				return available, nil
			}
			preview := func() (map[string][]byte, error) {
				return initialPreview(cmd.Context(), args[0], available)
			}
			result, err := workspace.Init(args[0], install, preview)
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Workspace ready: %s\n", args[0]); err != nil {
				return err
			}
			f.showInit(args[0], result)
			return nil
		},
	}
	cmd.Flags().BoolVar(&setup, "setup", false, "Install or verify Chromium before creating the workspace")
	return cmd
}

func (f *feedback) showInit(target string, result workspace.Result) {
	var created, kept []string
	for _, name := range slices.Sorted(maps.Keys(result)) {
		if result[name] {
			created = append(created, name)
		} else {
			kept = append(kept, name)
		}
	}
	title := "Your workspace is ready!"
	var rows [][2]string
	if len(created) > 0 {
		rows = append(rows, [2]string{"Created", strings.Join(created, ", ")})
	}
	if len(kept) > 0 {
		rows = append(rows, [2]string{"Kept", strings.Join(kept, ", ")})
	}
	if result["resume-modern.html"] || result["resume-modern.pdf"] {
		title = "Your first CV is ready!"
		rows = append(rows,
			[2]string{"Work from", target},
			[2]string{}, [2]string{"Edit", "resume.yaml"},
			[2]string{"Rebuild", "myresume build"},
			[2]string{"Live preview", "myresume serve --watch"},
		)
		f.success("🎉", title, rows...)
		return
	}
	f.block(title, rows...)
}

func initialPreview(ctx context.Context, target string, available bool) (map[string][]byte, error) {
	w := config.Defaults(target)
	doc, err := loadDocument(w.Resume.Default)
	if err != nil {
		return nil, err
	}
	results, err := planBuilds(w, nil, available)
	if err != nil {
		return nil, err
	}
	err = prepareBuilds(ctx, w, doc, results, true)
	files := results[0].files
	if err != nil {
		return nil, err
	}
	preview := make(map[string][]byte, len(files))
	for _, f := range files {
		preview[filepath.Base(f.path)] = f.data
	}
	return preview, nil
}
