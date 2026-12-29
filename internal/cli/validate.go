package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/resume"
	"github.com/spf13/cobra"
)

func validateCommand(f *feedback) *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "validate [file | --all]",
		Short: "Validate YAML or JSON against JSON Resume " + resume.SchemaVersion,
		Long:  "Validate a YAML or JSON CV against embedded JSON Resume " + resume.SchemaVersion + ". Without a file, use resume.default from the optional config.yaml (default: resume.yaml). An explicit file bypasses workspace configuration. Use --all to check the full workspace.",
		Args:  cobra.MaximumNArgs(1),
		PostRun: func(cmd *cobra.Command, args []string) {
			f.tip(f.validateTips(all, args)...)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			var path string
			if len(args) == 1 {
				if all {
					return errors.New("--all cannot be combined with a file")
				}
				path = args[0]
				if strings.TrimSpace(path) == "" {
					return errors.New("expected a file path")
				}
			} else {
				cwd, err := os.Getwd()
				if err != nil {
					return err
				}
				file, _ := cmd.Flags().GetString("config")
				w, err := config.Load(cwd, file, nil)
				if err != nil {
					return err
				}
				path = w.Resume.Default
				if all {
					base := cwd
					if file != "" {
						absolute, err := filepath.Abs(file)
						if err != nil {
							return err
						}
						base = filepath.Dir(absolute)
					}
					return validateWorkspace(cmd, base, w)
				}
			}
			return validateFiles(cmd, []string{path}, nil)
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "Check the default CV, publication sources and YAML/JSON files under resumes/")
	return cmd
}

func (f *feedback) validateTips(all bool, args []string) []string {
	tips := []string{f.sourceTip("Build your CV with ", "build", args)}
	if all {
		tips = append(tips, f.commandTip("Check your environment with ", "doctor"))
	}
	return tips
}

func validateWorkspace(cmd *cobra.Command, base string, w config.Workspace) error {
	paths := []string{filepath.Clean(w.Resume.Default)}
	for _, p := range w.Publications {
		paths = append(paths, filepath.Clean(p.Resume))
	}
	root := filepath.Join(base, "resumes")
	var problems []error
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path != root || !errors.Is(err, fs.ErrNotExist) {
				problems = append(problems, err)
			}
			return nil
		}
		if d.Type().IsRegular() {
			switch strings.ToLower(filepath.Ext(path)) {
			case ".json", ".yaml", ".yml":
				paths = append(paths, path)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	slices.Sort(paths)
	return validateFiles(cmd, slices.Compact(paths), problems)
}

func validateFiles(cmd *cobra.Command, paths []string, problems []error) error {
	for _, path := range paths {
		doc, err := resume.Load(path)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		if err := resume.Validate(doc); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", path, err))
		}
	}
	if len(problems) > 0 {
		return errors.Join(problems...)
	}
	if quiet, _ := cmd.Flags().GetBool("quiet"); !quiet {
		for _, path := range paths {
			cmd.Printf("%s: valid JSON Resume %s\n", path, resume.SchemaVersion)
		}
	}
	return nil
}
