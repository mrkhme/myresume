package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/resume"
	"github.com/spf13/cobra"
)

func validateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "validate [file]",
		Short: "Validate a YAML or JSON CV against JSON Resume " + resume.SchemaVersion,
		Long:  "Validate a .yaml, .yml or .json CV against embedded JSON Resume " + resume.SchemaVersion + ". Without a file, use resume.default from the workspace. An explicit file bypasses workspace configuration.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var path string
			if len(args) == 1 {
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
			}
			doc, err := resume.Load(path)
			if err != nil {
				return err
			}
			if err := resume.Validate(doc); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			if quiet, _ := cmd.Flags().GetBool("quiet"); !quiet {
				cmd.Printf("%s: valid JSON Resume %s\n", path, resume.SchemaVersion)
			}
			return nil
		},
	}
}
