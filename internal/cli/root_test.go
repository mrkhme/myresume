package cli

import (
	"runtime"
	"strings"
	"testing"
)

func invoke(args ...string) (int, string, string) {
	var out, diag strings.Builder
	code := Run(args, &out, &diag, BuildInfo{Version: "dev", Commit: "unknown", Date: "unknown"})
	return code, out.String(), diag.String()
}

func TestHelp(t *testing.T) {
	for _, args := range [][]string{{}, {"-h"}, {"--help"}} {
		code, out, diag := invoke(args...)
		for _, want := range []string{"init", "version", "--verbose", "--quiet", "--no-color"} {
			if !strings.Contains(out, want) {
				t.Errorf("%v: help missing %q", args, want)
			}
		}
		if code != 0 || !strings.Contains(out, "myresume") || diag != "" {
			t.Errorf("%v: got %d, %q, %q", args, code, out, diag)
		}
	}
}

func TestInvalidInput(t *testing.T) {
	for _, args := range [][]string{{"nonsense"}, {"--invalid"}, {"version", "extra"}, {"-q", "version", "--invalid"}} {
		code, out, diag := invoke(args...)
		if code == 0 || out != "" || !strings.Contains(diag, args[len(args)-1]) || !strings.Contains(diag, "--help") || strings.Count(diag, "Error:") != 1 {
			t.Errorf("%v: got %d, %q, %q", args, code, out, diag)
		}
	}
}

func TestDiagnostics(t *testing.T) {
	_, want, _ := invoke("version")
	for _, tc := range []struct {
		args  []string
		debug bool
	}{
		{[]string{"version", "-v", "--no-color"}, true},
		{[]string{"version"}, false},
		{[]string{"--verbose", "version"}, true},
		{[]string{"--quiet", "version"}, false},
		{[]string{"version", "-q"}, false},
	} {
		code, out, diag := invoke(tc.args...)
		if code != 0 || out != want || strings.Contains(out+diag, "\x1b") || (tc.debug && !strings.Contains(diag, "myresume version")) || (!tc.debug && diag != "") {
			t.Errorf("%v: got %d, %q, %q", tc.args, code, out, diag)
		}
	}
}

func TestConflict(t *testing.T) {
	for _, args := range [][]string{{"version", "-q", "-v"}, {"--verbose", "--quiet", "version"}} {
		code, out, diag := invoke(args...)
		if code == 0 || out != "" || !strings.Contains(diag, "--quiet") || !strings.Contains(diag, "--verbose") {
			t.Errorf("%v: got %d, %q, %q", args, code, out, diag)
		}
	}
}

func TestVersion(t *testing.T) {
	code, out, diag := invoke("version")
	if code != 0 || diag != "" {
		t.Fatalf("got %d, %q", code, diag)
	}
	for _, field := range []string{"myresume dev", "Commit: unknown", "Built: unknown", runtime.Version(), runtime.GOOS + "/" + runtime.GOARCH} {
		if !strings.Contains(out, field) {
			t.Errorf("missing %q in %q", field, out)
		}
	}
	code, out, diag = invoke("version", "--help")
	if code != 0 || diag != "" || !strings.Contains(out, "myresume version") || strings.Contains(out, "Commit:") {
		t.Fatalf("help: %d %q %q", code, out, diag)
	}
}
