package cli

import (
	"fmt"
	"io"
	"log/slog"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/server"
	"github.com/spf13/cobra"
)

// Run executes one invocation and returns its process exit code.
func Run(args []string, stdout, stderr io.Writer, build BuildInfo) int {
	root := &cobra.Command{
		Use:           "myresume",
		Short:         "Manage and publish your CV",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}
	root.CompletionOptions.DisableDefaultCmd = true
	flags := root.PersistentFlags()
	flags.StringP("config", "c", "", "Path to workspace configuration (default config.yaml)")
	flags.BoolP("verbose", "v", false, "Show debug diagnostics on stderr")
	flags.BoolP("quiet", "q", false, "Suppress diagnostics except errors")
	// All output is plain text, including when redirected.
	flags.Bool("no-color", false, "Disable colored output")
	f := &feedback{out: stderr, interactive: terminal(stdout) && terminal(stderr)}
	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		level, err := config.LogLevel(cmd.Flags())
		if err != nil {
			return err
		}
		f.level = level
		logger := slog.New(slog.NewTextHandler(cmd.ErrOrStderr(), &slog.HandlerOptions{Level: level}))
		logger.Debug("Running command", "command", cmd.CommandPath())
		return nil
	}
	root.AddCommand(buildCommand(f), doctorCommand(build), initCommand(f), serveCommand(f),
		setupCommand(f), siteCommand(), templateCommand(f), validateCommand(f), versionCommand(build))
	root.SetArgs(append([]string{}, args...))
	root.SetOut(stdout)
	root.SetErr(stderr)
	if err := root.Execute(); err != nil {
		fmt.Fprintf(stderr, "Error: %s\nRun 'myresume --help' for usage.\n", server.Redact(err.Error()))
		return 1
	}
	return 0
}
