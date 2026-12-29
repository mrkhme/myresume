package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mrkhme/myresume/internal/importer"
	"github.com/spf13/cobra"
)

func importCommand(f *feedback) *cobra.Command {
	var target string
	var opts importer.Options
	var ai, remote bool
	var provider string
	cmd := &cobra.Command{
		Use:   "import <file> -o <new.yaml>",
		Short: "Import a local DOCX, DOC or PDF CV into a new YAML file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !ai && (remote || cmd.Flags().Changed("ai-provider")) {
				return errors.New("AI options require --ai")
			}
			if ai {
				if provider != "openai" {
					return errors.New("unknown AI provider, expected openai")
				}
				if !remote {
					return errors.New("OpenAI requires --allow-remote-ai to send uncertain passages")
				}
				if strings.TrimSpace(os.Getenv("OPENAI_API_KEY")) == "" {
					return errors.New("set OPENAI_API_KEY to use OpenAI")
				}
				opts.Suggest = func(ctx context.Context, notes []string) []string {
					result, err := importer.Assist(ctx, notes)
					if err != nil && !f.quiet {
						fmt.Fprintln(cmd.ErrOrStderr(), "Warning:", err)
					}
					return result
				}
			}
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
	cmd.Flags().BoolVar(&ai, "ai", false, "Suggest sections for review points using OPENAI_API_KEY")
	cmd.Flags().StringVar(&provider, "ai-provider", "openai", "AI provider for --ai")
	cmd.Flags().BoolVar(&remote, "allow-remote-ai", false, "Allow sending uncertain CV passages to OpenAI for this import")
	return cmd
}
