package cli

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildFeedback(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Private}")
	code, out, diag := invoke("build")
	if code != 0 || !strings.Contains(out, "resume-modern.html") || !strings.Contains(diag, "No file") ||
		!strings.Contains(diag, "html (automatic)") || !strings.Contains(diag, "modern (builtin)") || strings.Contains(diag, "Tip:") {
		t.Fatal(code, out, diag)
	}
	buildFile(t, "demo/config.yaml", "output: {directory: web}\nbuilds: [{name: default, template: modern, formats: [pdf]}]")
	buildFile(t, "demo/templates/modern/index.html", `<link href="{{style .basics.name}}">{{template "cv.html" .}}`)
	buildFile(t, "demo/templates/modern/Private.css", "body{}")
	buildFile(t, "demo/templates/modern/components/cv.html", "{{.basics.name}}")
	buildFile(t, "demo/web/other-modern.pdf", "old")
	buildFile(t, "other.yaml", "basics: {name: Private.css}")
	args := []string{"build", "-c", "demo/config.yaml", "other.yaml", "--format", "html"}
	code, out, diag = invoke(args...)
	for _, want := range []string{filepath.Join("demo", "config.yaml"), "other.yaml", "modern (workspace)", "web", "other-modern.html"} {
		if code != 0 || !strings.Contains(diag, want) || strings.Contains(diag, "other-modern.pdf") || strings.Contains(diag, "automatic") {
			t.Fatal(code, out, diag)
		}
	}
	code, verboseOut, verbose := invoke(append(args, "-v")...)
	for _, want := range []string{"index.html", "cv.html", "Embedded assets", "Render time", "Existing other-modern.pdf"} {
		if code != 0 || !strings.Contains(verbose, want) || out != verboseOut || strings.Contains(diag+verbose, "Private") || strings.Contains(diag+verbose, "setup") {
			t.Fatal(code, verboseOut, verbose)
		}
	}
	if code, out, diag := invoke(append(args, "-q")...); code != 0 || out != "" || diag != "" {
		t.Fatal(code, out, diag)
	}
	if code, out, diag := invoke("build", "missing.yaml", "-q"); code != 1 || out != "" || !strings.Contains(diag, "Error:") || strings.Contains(diag, "ready") {
		t.Fatal(code, out, diag)
	}
}

func TestInteractiveTips(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Private}")
	var diag strings.Builder
	f := &feedback{out: &diag, interactive: true}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"build"}, "myresume setup"},
		{[]string{"validate"}, "myresume build"},
		{[]string{"template", "init", "custom"}, "myresume build --template"},
	} {
		diag.Reset()
		cmd := buildCommand(f)
		switch tc.args[0] {
		case "validate":
			cmd = validateCommand(f)
		case "template":
			cmd = templateCommand(f)
		}
		cmd.SetOut(io.Discard)
		cmd.SetArgs(tc.args[1:])
		if err := cmd.Execute(); err != nil || strings.Count(diag.String(), "Tip:") != 1 || !strings.Contains(diag.String(), tc.want) {
			t.Fatal(err, diag.String())
		}
	}
	for _, tc := range []struct {
		auto, pdf bool
		kind      string
		want      []string
	}{
		{true, false, "html", []string{"myresume setup"}},
		{true, true, "html", []string{"myresume template list", "myresume site --output website"}},
		{false, false, "md", []string{"myresume template list", "--format md"}},
	} {
		tips := f.buildTips(tc.auto, tc.pdf, tc.kind, nil)
		for _, want := range tc.want {
			if len(tips) != len(tc.want) || !strings.Contains(strings.Join(tips, " "), want) {
				t.Fatal(tips)
			}
		}
	}
	diag.Reset()
	f.level = slog.LevelError
	f.tip("hidden")
	file, err := os.CreateTemp(t.TempDir(), "output")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if tty, ansi := terminal(file); tty || ansi || diag.Len() != 0 {
		t.Fatal("tip in quiet mode or redirected output treated as terminal")
	}
}
