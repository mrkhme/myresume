package cli

import (
	"context"
	"fmt"
	"maps"
	"os"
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
		Use:     "init [directory]",
		Short:   "Create a CV workspace without replacing existing files",
		Long:    "Without a directory, share settings and templates in ~/.myresume and create a CV here. Use init . or init <directory> for a standalone workspace. Preview a new CV as HTML and, when Chromium is available, PDF.",
		Example: "  myresume init\n  myresume init ./my-cv\n  myresume init .\n  myresume init ./demo --setup",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 || len(args) == 1 && strings.TrimSpace(args[0]) == "" {
				return fmt.Errorf("expected at most one directory. Usage: %s", cmd.UseLine())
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
			target := "."
			if len(args) > 0 {
				target = args[0]
			}
			w := config.Defaults(target)
			var result workspace.Result
			preview := func() (map[string][]byte, error) { return initialPreview(cmd.Context(), w, available) }
			var err error
			if len(args) > 0 {
				result, err = workspace.Init(target, install, preview)
			} else {
				w, err = sharedWorkspace()
				if err != nil {
					return err
				}
				layout := workspace.Shared{
					Config: w.ConfigFile, Source: w.RawResume, Templates: w.Templates.Directory,
					Output: w.Output.Directory, Stem: config.Build{Template: w.Templates.Default}.Stem(w.Resume.Default),
				}
				result, err = layout.Init(install, preview)
			}
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Workspace ready: %s\n", target); err != nil {
				return err
			}
			f.showInit(target, filepath.Clean(w.RawResume), result)
			return nil
		},
	}
	cmd.Flags().BoolVar(&setup, "setup", false, "Install or verify Chromium before creating the workspace")
	return cmd
}

func sharedWorkspace() (config.Workspace, error) {
	if _, err := os.Lstat("config.yaml"); err == nil {
		return config.Workspace{}, fmt.Errorf("local config.yaml exists. Use myresume init .")
	} else if !os.IsNotExist(err) {
		return config.Workspace{}, err
	}
	w, err := config.Load(".", "", nil)
	if err != nil {
		return config.Workspace{}, err
	}
	if w.ConfigFile == "" {
		w.ConfigFile, err = config.GlobalFile()
		if err != nil {
			return config.Workspace{}, err
		}
		if os.Getenv("MYRESUME_TEMPLATES_DIRECTORY") == "" {
			w.Templates.Directory = filepath.Join(filepath.Dir(w.ConfigFile), "templates")
		}
	}
	// The example always uses the HTML template, independent of named builds.
	w.Templates.Default = "modern"
	return w, nil
}

func (f *feedback) showInit(target, source string, result workspace.Result) {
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
	if slices.ContainsFunc(created, func(path string) bool { return strings.HasSuffix(path, ".html") || strings.HasSuffix(path, ".pdf") }) {
		title = "Your first CV is ready!"
		rows = append(rows,
			[2]string{"Work from", target},
			[2]string{}, [2]string{"Edit", source},
			[2]string{"Rebuild", "myresume build"},
			[2]string{"Live preview", "myresume serve --watch"},
		)
		f.success("🎉", title, rows...)
		return
	}
	f.block(title, rows...)
}

func initialPreview(ctx context.Context, w config.Workspace, available bool) (map[string][]byte, error) {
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
