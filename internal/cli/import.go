package cli

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/mrkhme/myresume/internal/importer"
	"github.com/spf13/cobra"
)

func importCommand(f *feedback) *cobra.Command {
	var target string
	var opts importer.Options
	cmd := &cobra.Command{
		Use:   "import <file> -o <new.yaml>",
		Short: "Import a local DOCX, DOC or PDF CV into a new YAML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			count, err := importer.Import(cmd.Context(), args[0], target, opts)
			if err != nil {
				return err
			}
			if !f.quiet {
				if strings.EqualFold(filepath.Ext(args[0]), ".doc") {
					fmt.Fprintln(cmd.ErrOrStderr(), "Warning: DOC conversion may lose content")
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s: review points: %d\n", target, count)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&target, "output", "o", "", "New .yaml or .yml file (required)")
	cmd.Flags().BoolVar(&opts.OCR, "ocr", false, "Read scanned PDF pages locally using Poppler and Tesseract (nld+eng)")
	return cmd
}
