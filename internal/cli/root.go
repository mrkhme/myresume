package cli

import (
	"fmt"
	"io"
	"log/slog"
	"slices"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/spf13/cobra"
)

// Run executes one invocation and returns its process exit code.
func Run(args []string, stdout, stderr io.Writer, build BuildInfo) int {
	return run(args, stdout, stderr, build, terminal)
}

func run(args []string, stdout, stderr io.Writer, build BuildInfo, detect func(io.Writer) (tty, ansi bool)) int {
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
	outTTY, outANSI := detect(stdout)
	errTTY, errANSI := detect(stderr)
	f := &feedback{interactive: outTTY && errTTY, ansi: outANSI && errANSI}
	flags.StringVarP(&f.configFile, "config", "c", "", "Path to workspace configuration (config.yaml, then ~/.myresume/config.yaml)")
	flags.BoolP("verbose", "v", false, "Show debug diagnostics on stderr")
	flags.BoolVarP(&f.quiet, "quiet", "q", false, "Suppress diagnostics except errors")
	flags.BoolVar(&f.noColor, "no-color", false, "Disable symbols and color, keeping terminal spacing")
	if f.interactive {
		stdout, stderr = terminalWriter{stdout, f}, terminalWriter{stderr, f}
		defer f.separate()
	}
	f.out = stderr
	parsed := false
	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		parsed = true
		level, err := config.LogLevel(cmd.Flags())
		if err != nil {
			return err
		}
		f.level = level
		logger := slog.New(slog.NewTextHandler(cmd.ErrOrStderr(), &slog.HandlerOptions{Level: level}))
		logger.Debug("Running command", "command", cmd.CommandPath())
		return nil
	}
	root.AddCommand(buildCommand(f), doctorCommand(build), editCommand(), importCommand(f), initCommand(f), serveCommand(f),
		setupCommand(f), siteCommand(), templateCommand(f), validateCommand(f), versionCommand(build))
	root.SetArgs(append([]string{}, args...))
	root.SetOut(stdout)
	root.SetErr(stderr)
	if err := root.Execute(); err != nil {
		// Cobra can reject an unknown command before parsing global flags.
		if !parsed {
			flags.ParseErrorsAllowlist.UnknownFlags = true
			if flags.Parse(args) != nil {
				f.quiet = f.quiet || slices.Contains(args, "-q") || slices.Contains(args, "--quiet")
				f.noColor = f.noColor || slices.Contains(args, "--no-color")
			}
		}
		fmt.Fprintln(stderr, diagnostic(stderr, red, "✗", "Error: "+err.Error()))
		fmt.Fprintln(stderr, "Run 'myresume --help' for usage.")
		return 1
	}
	return 0
}
