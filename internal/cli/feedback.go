package cli

import (
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"os"
	"text/tabwriter"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/server"
)

type feedback struct {
	out         io.Writer
	level       slog.Level
	interactive bool
}

func terminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	return ok && isTerminal(file.Fd())
}

func configLabel(w config.Workspace) string {
	if w.ConfigFile == "" {
		return "No file (defaults and overrides)"
	}
	return w.ConfigFile
}

func writeBlock(out io.Writer, title string, rows ...[2]string) {
	t := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(t, server.Redact(title))
	for _, row := range rows {
		fmt.Fprintf(t, "  %s\t%s\n", server.Redact(row[0]), server.Redact(row[1]))
	}
	t.Flush()
}

func (f *feedback) block(title string, rows ...[2]string) {
	if f.level != slog.LevelError {
		writeBlock(f.out, title, rows...)
	}
}

func (f *feedback) tip(candidates ...string) {
	if f.interactive && f.level != slog.LevelError && len(candidates) > 0 {
		fmt.Fprintln(f.out, "Tip:", server.Redact(candidates[rand.IntN(len(candidates))]))
	}
}
