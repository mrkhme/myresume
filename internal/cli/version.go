package cli

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/mrkhme/myresume/internal/updates"
	"github.com/spf13/cobra"
)

// BuildInfo holds the release metadata supplied by the linker.
type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

func versionCommand(build BuildInfo) *cobra.Command {
	var check bool
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Show version and build information",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if check {
				ctx, cancel := context.WithTimeout(cmd.Context(), 10*time.Second)
				defer cancel()
				message, err := updates.Check(ctx, http.DefaultClient, installedCommit(build))
				if err != nil {
					return fmt.Errorf("check for updates: %w", err)
				}
				_, err = fmt.Fprintln(cmd.OutOrStdout(), message)
				return err
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "myresume %s\nCommit: %s\nBuilt: %s\nGo: %s\nPlatform: %s/%s\n", build.Version, build.Commit, build.Date, runtime.Version(), runtime.GOOS, runtime.GOARCH)
			return err
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "Check GitHub for a newer successful main build without installing it")
	return cmd
}

// go install ...@main records a pseudo-version instead of linker metadata.
func installedCommit(build BuildInfo) string {
	if build.Commit != "unknown" {
		return build.Commit
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if i := strings.LastIndexByte(info.Main.Version, '-'); i >= 0 {
			return info.Main.Version[i+1:]
		}
	}
	return build.Commit
}
