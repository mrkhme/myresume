package cli

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/config"
)

func unicodeTerminal(t *testing.T) {
	t.Setenv("TERM", "xterm")
	t.Setenv("WT_SESSION", "test")
	t.Setenv("LC_ALL", "en_US.UTF-8")
}

func runTerminal(stdout, stderr bool, args ...string) (int, string, string) {
	var out, diag strings.Builder
	code := run(args, &out, &diag, BuildInfo{"dev", "unknown", "unknown"}, func(w io.Writer) (bool, bool) {
		if w == &out {
			return stdout, false
		}
		return stderr, false
	})
	return code, out.String(), diag.String()
}

func TestTerminalChannels(t *testing.T) {
	unicodeTerminal(t)
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Private}")
	for _, args := range [][]string{{"--help"}, {"version"}, {"--invalid"}, {"bogus", "--no-color"}, {"-q", "--help"}, {"version", "-q"}, {"-q", "bogus"}, {"build", "-q"}, {"doctor", "-q"}, {"validate"}} {
		wantCode, stdout, stderr := invoke(args...)
		for _, tty := range [][2]bool{{false, true}, {true, false}, {true, true}} {
			code, out, diag := runTerminal(tty[0], tty[1], args...)
			wantOut, wantDiag := stdout, stderr
			if tty[0] && tty[1] && !strings.Contains(strings.Join(args, " "), "-q") {
				switch args[0] {
				case "validate":
					wantOut = "\n" + stdout + "\n"
					wantDiag = "💡 Tip: Build your CV with myresume build\n\n"
				case "bogus":
					wantDiag = "\n" + stderr + "\n"
				case "--invalid":
					wantDiag = "\n✗ " + stderr + "\n"
				default:
					wantOut = "\n" + stdout + "\n"
				}
			}
			if code != wantCode || out != wantOut || diag != wantDiag {
				t.Errorf("%v tty=%v: %d %q %q, want %d %q %q", args, tty, code, out, diag, wantCode, wantOut, wantDiag)
			}
		}
	}
	_, version, _ := invoke("version")
	if code, out, diag := runTerminal(true, true, "version", "--verbose"); code != 0 || out != version+"\n" || !strings.HasPrefix(diag, "\ntime=") || !strings.HasSuffix(diag, "command=\"myresume version\"\n") {
		t.Fatal(code, out, diag)
	}
}

func TestTerminalFeedback(t *testing.T) {
	unicodeTerminal(t)
	buildFixture(t)
	show := func(args ...string) string {
		t.Helper()
		var screen strings.Builder
		if code := run(args, &screen, &screen, BuildInfo{Version: "dev"}, func(io.Writer) (bool, bool) { return true, false }); code != 0 {
			t.Fatal(code, screen.String())
		}
		return screen.String()
	}
	const files = "config.yaml, resume-modern.html, resume.yaml"
	if got := show("init", "demo"); got != "\nWorkspace ready: demo\n\n🎉 Your first CV is ready!\n\n  Created       "+files+"\n  Work from     demo\n\n  Edit          resume.yaml\n  Rebuild       myresume build\n  Live preview  myresume serve --watch\n\n" {
		t.Fatalf("%q", got)
	}
	if got := show("init", "demo"); got != "\nWorkspace ready: demo\n\n✓ Your workspace is ready!\n\n  Kept  "+files+"\n\n" {
		t.Fatalf("%q", got)
	}
	buildFile(t, "resume.yaml", "basics: {name: Private}")
	got := show("build")
	for _, want := range []string{"\n\n✓ Your CV is ready!\n\n", "\n\n  Written ", "\n\n💡 Tip: ", "myresume setup"} {
		if !strings.Contains(got, want) || !strings.HasSuffix(got, "\n\n") || strings.Contains(got, "\n\n\n") || strings.Contains(got, "Private") {
			t.Fatalf("%q", got)
		}
	}
	report := show("doctor")
	if !strings.Contains(report, "⚠ Warning:") || strings.Contains(report, "Private") || strings.Contains(report, "Tip:") || !strings.HasSuffix(report, "\n\n") {
		t.Fatalf("%q", report)
	}
	plain := strings.NewReplacer("✓ ", "", "💡 ", "").Replace(got)
	if show("build", "--no-color") != plain || show("doctor", "--no-color") != strings.ReplaceAll(report, "⚠ ", "") {
		t.Fatal("--no-color changed spacing or retained symbols")
	}
	t.Setenv("TERM", "dumb")
	if show("build") != plain {
		t.Fatal("dumb terminal")
	}
	t.Setenv("TERM", "")
	t.Setenv("WT_SESSION", "")
	t.Setenv("LC_ALL", "C")
	t.Setenv("LANG", "en_US.UTF-8")
	if show("build") != plain {
		t.Fatal("limited terminal")
	}
	for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		t.Setenv(key, "")
	}
	if show("build") != plain {
		t.Fatal("unknown terminal")
	}
}

func TestTerminalWatch(t *testing.T) {
	unicodeTerminal(t)
	var screen strings.Builder
	f := &feedback{interactive: true}
	f.out = terminalWriter{&screen, f}
	w := config.Defaults(t.TempDir())
	const secret = "0dbeaf2e-8e22-498d-ac22-d6b0464c5c37"
	w.Publications[0].Path = "/" + secret
	f.serveStatus(w, "localhost:8080", true, false)
	f.separate()
	if s := screen.String(); !strings.HasPrefix(s, "\n✓ Your server is ready!\n\n") || !strings.Contains(s, "\n\n💡 Tip:") || !strings.HasSuffix(s, "\n\n") || strings.Contains(s, secret) {
		t.Fatalf("%q", s)
	}
	fmt.Fprintln(f.out, "changed")
	fmt.Fprintln(f.out, "changed")
	f.separate()
	if s := screen.String(); !strings.HasSuffix(s, "\n\nchanged\nchanged\n\n") {
		t.Fatalf("%q", s)
	}
}
