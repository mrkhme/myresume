package cli

import (
	"io"
	"strings"
	"testing"
)

func TestErrorColor(t *testing.T) {
	unicodeTerminal(t)
	t.Setenv("NO_COLOR", "")
	const secret = "0dbeaf2e-8e22-498d-ac22-d6b0464c5c37"
	check := func(ttyOut, ttyErr, ansiOut, ansiErr bool, args ...string) string {
		t.Helper()
		var out, diag strings.Builder
		code := run(args, &out, &diag, BuildInfo{}, func(w io.Writer) (bool, bool) {
			if w == &out {
				return ttyOut, ansiOut
			}
			return ttyErr, ansiErr
		})
		if code != 1 || out.Len() != 0 || strings.Contains(diag.String(), secret) {
			t.Fatal(code, out.String(), diag.String())
		}
		return diag.String()
	}
	const message = "Error: unknown command \"[private]\" for \"myresume\""
	const help = "\nRun 'myresume --help' for usage.\n"
	const plain = message + help
	const spaced = "\n" + plain + "\n"
	const symbols = "\n✗ " + plain + "\n"
	const colored = "\n\x1b[31m✗ " + message + "\x1b[0m" + help + "\n"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{secret}, colored},
		{[]string{secret, "--quiet"}, plain},
		{[]string{"-q", secret}, plain},
		{[]string{secret, "--no-color"}, spaced},
		{[]string{"--no-color=true", secret}, spaced},
	} {
		if got := check(true, true, true, true, tc.args...); got != tc.want {
			t.Errorf("%v: %q, want %q", tc.args, got, tc.want)
		}
	}
	for _, side := range []bool{false, true} {
		if got := check(side, !side, true, true, secret); got != plain {
			t.Errorf("redirected: %q", got)
		}
		if got := check(true, true, side, !side, secret); got != symbols {
			t.Errorf("limited color: %q", got)
		}
	}
	if got := check(true, true, true, true, "--verbose=invalid", "--no-color"); !strings.HasPrefix(got, "\nError: ") || strings.Contains(got, "\x1b") {
		t.Errorf("invalid flag: %q", got)
	}
	t.Setenv("NO_COLOR", "0")
	if got := check(true, true, true, true, secret); got != symbols {
		t.Errorf("NO_COLOR: %q", got)
	}
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if got := check(true, true, true, true, secret); got != spaced {
		t.Errorf("dumb: %q", got)
	}
	t.Setenv("TERM", "xterm")
	t.Setenv("WT_SESSION", "")
	t.Setenv("LC_ALL", "C")
	if got := check(true, true, true, true, secret); got != strings.Replace(colored, "✗ ", "", 1) {
		t.Errorf("ASCII: %q", got)
	}
}

func TestDoctorColor(t *testing.T) {
	unicodeTerminal(t)
	t.Setenv("NO_COLOR", "")
	buildFixture(t)
	var out strings.Builder
	w := terminalWriter{&out, &feedback{interactive: true, ansi: true}}
	const secret = "0dbeaf2e-8e22-498d-ac22-d6b0464c5c37"
	if err := runDoctor(w, secret+".yaml", "Failed: test", false); err == nil {
		t.Fatal("missing configuration accepted")
	}
	report := out.String()
	for _, want := range []string{
		"Version        Failed: test\n",
		"Configuration  \x1b[31mFailed: [private].yaml\x1b[0m\n",
		"Chromium       \x1b[33m⚠ Warning: PDF unavailable. Run myresume setup\x1b[0m\n",
	} {
		if !strings.Contains(report, want) || strings.Contains(report, secret) || strings.Count(report, "\x1b") != 4 {
			t.Fatalf("want %q in %q", want, report)
		}
	}
}
