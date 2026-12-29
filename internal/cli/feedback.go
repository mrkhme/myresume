package cli

import (
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/server"
)

type feedback struct {
	out            io.Writer
	level          slog.Level
	interactive    bool
	ansi           bool
	configFile     string
	quiet, noColor bool

	mu    sync.Mutex
	last  io.Writer
	blank bool
}

// The two channels share paragraph boundaries, including concurrent server logs.
type terminalWriter struct {
	dst io.Writer
	*feedback
}

func (w terminalWriter) Write(p []byte) (int, error) {
	if w.quiet || len(p) == 0 {
		return w.dst.Write(p)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.last == nil {
		if _, err := fmt.Fprintln(w.dst); err != nil {
			return 0, err
		}
	}
	w.last, w.blank = w.dst, false
	return w.dst.Write(p)
}

func (f *feedback) separate() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.last != nil && !f.blank {
		fmt.Fprintln(f.last)
		f.blank = true
	}
}

func (f *feedback) symbol(s string) string {
	if !f.interactive || f.quiet || f.noColor || os.Getenv("TERM") == "dumb" {
		return ""
	}
	if runtime.GOOS == "windows" {
		if os.Getenv("WT_SESSION") != "" {
			return s + " "
		}
	} else {
		for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
			if locale := os.Getenv(key); locale != "" {
				encoding, _, _ := strings.Cut(strings.ToLower(locale), "@")
				if strings.HasSuffix(encoding, "utf-8") || strings.HasSuffix(encoding, "utf8") {
					return s + " "
				}
				break
			}
		}
	}
	return ""
}

func terminal(w io.Writer) (tty, ansi bool) {
	file, ok := w.(*os.File)
	if !ok {
		return false, false
	}
	return terminalMode(file.Fd())
}

const (
	red    = "\x1b[31m"
	yellow = "\x1b[33m"
)

func diagnostic(out io.Writer, color, symbol, message string) string {
	message = server.Redact(message)
	w, ok := out.(terminalWriter)
	if !ok || w.quiet || w.noColor || os.Getenv("TERM") == "dumb" {
		return message
	}
	if symbol != "" {
		message = w.symbol(symbol) + message
	}
	if w.ansi && os.Getenv("NO_COLOR") == "" {
		return color + message + "\x1b[0m"
	}
	return message
}

func configLabel(w config.Workspace) string {
	if w.ConfigFile == "" {
		return "No file (defaults and overrides)"
	}
	return w.ConfigFile
}

func writeBlock(out io.Writer, title string, rows ...[2]string) {
	w, interactive := out.(terminalWriter)
	interactive = interactive && !w.quiet
	if interactive {
		w.separate()
	}
	fmt.Fprintln(out, server.Redact(title))
	width := 0
	for _, row := range rows {
		width = max(width, utf8.RuneCountInString(server.Redact(row[0])))
	}
	gap := interactive
	for _, row := range rows {
		if row == [2]string{} {
			gap = interactive
			continue
		}
		if gap {
			w.separate()
			gap = false
		}
		fmt.Fprintf(out, "  %-*s  %s\n", width, server.Redact(row[0]), server.Redact(row[1]))
	}
}

func (f *feedback) block(title string, rows ...[2]string) {
	f.success("✓", title, rows...)
}

func (f *feedback) success(symbol, title string, rows ...[2]string) {
	if f.level != slog.LevelError {
		writeBlock(f.out, f.symbol(symbol)+title, rows...)
	}
}

func (f *feedback) tip(candidates ...string) {
	if f.interactive && f.level != slog.LevelError && len(candidates) > 0 {
		f.separate()
		fmt.Fprintln(f.out, f.symbol("💡")+"Tip:", server.Redact(candidates[rand.IntN(len(candidates))]))
	}
}
