package config

import (
	"errors"
	"log/slog"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// LogLevel resolves options for a single invocation without reading a workspace.
func LogLevel(flags *pflag.FlagSet) (slog.Level, error) {
	v := viper.New()
	if err := v.BindPFlags(flags); err != nil {
		return 0, err
	}
	verbose, quiet := v.GetBool("verbose"), v.GetBool("quiet")
	switch {
	case verbose && quiet:
		return 0, errors.New("--verbose and --quiet cannot be used together")
	case verbose:
		return slog.LevelDebug, nil
	case quiet:
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, nil
	}
}
