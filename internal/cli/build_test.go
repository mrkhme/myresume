package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/config"
)

func buildFixture(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, key := range []string{"RESUME_DEFAULT", "OUTPUT_DIRECTORY", "OUTPUT_FORMATS", "TEMPLATES_DEFAULT", "TEMPLATES_DIRECTORY"} {
		t.Setenv("MYRESUME_"+key, "")
	}
}

func buildFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func checkPage(t *testing.T, path, want string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(b), want) {
		t.Fatalf("%s: expected %q, error %v", path, want, err)
	}
}

func TestInvalidCSSKeepsExistingBuild(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Example}")
	buildFile(t, "templates/own/index.html", `<link href="{{style "web.css"}}">`)
	buildFile(t, "resume-own.html", "previous version")
	for _, css := range []string{`@import "remote.css";`, "a{background:url(https://example.invalid/bg.png)}", "a{background:url(missing.gif)}"} {
		buildFile(t, "templates/own/web.css", css)
		code, out, diag := invoke("build", "--template", "own", "--format", "html")
		if code == 0 || out != "" || !strings.Contains(diag, "web.css") {
			t.Fatal(code, out, diag)
		}
		checkPage(t, "resume-own.html", "previous version")
	}
}

func TestBuild(t *testing.T) {
	buildFixture(t)
	if code, out, _ := invoke("build", "--help"); code != 0 || !strings.Contains(out, "HTML only") {
		t.Fatal(out)
	}
	if code, _, diag := invoke("init", "."); code != 0 {
		t.Fatal(diag)
	}
	if code, out, diag := invoke("build", "--format", "html"); code != 0 || !strings.Contains(out, "resume-modern.html") {
		t.Fatal(code, out, diag)
	}
	checkPage(t, "resume-modern.html", "John Doe")
	buildFile(t, "cv/config.yaml", "resume:\n  default: missing.yml\noutput:\n  directory: web\nbuilds: [{name: test, template: own, formats: [pdf]}]\ntemplates:\n  default: own\n")
	buildFile(t, "cv/templates/own/index.html", "<p>{{.basics.name}}</p>")
	buildFile(t, "other.json", "{\"basics\":{\"name\":\"Fiction & Co\"}}")
	args := []string{"build", "-c", "cv/config.yaml", "other.json", "--format", "html"}
	if code, _, diag := invoke(args...); code != 0 {
		t.Fatal(diag)
	}
	checkPage(t, "cv/web/other-own.html", "<p>Fiction &amp; Co</p>")
	buildFile(t, "cv/templates/own/index.html", "{{")
	buildFile(t, "bad.yaml", "skills: [{level: 4}]")
	for _, a := range [][]string{args, {"build", "bad.yaml"}, {"build", "-c", "cv/config.yaml"}, {"build", "a", "b"}, {"build", " "}} {
		if code, out, diag := invoke(a...); code == 0 || out != "" || diag == "" {
			t.Errorf("%v: %d %q %q", a, code, out, diag)
		}
	}
	checkPage(t, "cv/web/other-own.html", "<p>Fiction &amp; Co</p>")
	checkPage(t, "resume-modern.html", "John Doe")
}

func TestBuildFormats(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Example}")
	if code, out, diag := invoke("build"); code != 0 || !strings.Contains(out, "resume-modern.html") {
		t.Fatal(code, out, diag)
	}
	checkPage(t, "resume-modern.html", "Example")
	if _, err := os.Stat("resume-modern.pdf"); !os.IsNotExist(err) {
		t.Fatal("unexpected PDF", err)
	}
	buildFile(t, "resume-modern.html", "previous")
	buildFile(t, "config.yaml", "builds: [{name: test, template: modern, formats: [html, pdf]}]")
	for _, args := range [][]string{{"build"}, {"build", "--format", "pdf"}} {
		if code, out, diag := invoke(args...); code == 0 || out != "" || !strings.Contains(diag, "myresume setup") {
			t.Fatal(code, out, diag)
		}
		checkPage(t, "resume-modern.html", "previous")
	}
	t.Setenv("MYRESUME_OUTPUT_FORMATS", "html")
	t.Setenv("MYRESUME_TEMPLATES_DEFAULT", "missing")
	if code, out, diag := invoke("build", "--template", "modern"); code != 0 {
		t.Fatal(out, diag)
	}
	checkPage(t, "resume-modern.html", "Example")
	for _, args := range [][]string{{"build"}, {"build", "--format", "png", "--template", "modern"}, {"build", "--template", "../invalid"}} {
		if code, out, diag := invoke(args...); code == 0 || out != "" || diag == "" {
			t.Fatal(code, out, diag)
		}
	}
}

func TestAutomaticPDFIntegration(t *testing.T) {
	if os.Getenv("MYRESUME_TEST_PDF") != "1" {
		t.Skip("requires installed renderer")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	buildFixture(t)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	buildFile(t, "resume.yaml", "basics: {name: Example}")
	if code, _, diag := invoke("build", "-v"); code != 0 || !strings.Contains(diag, "html, pdf (automatic)") || !strings.Contains(diag, "Chromium") {
		t.Fatal(diag)
	}
	checkPage(t, "resume-modern.html", "Example")
	checkPage(t, "resume-modern.pdf", "%PDF-")

	buildFile(t, "resume-modern.pdf", "previous")
	if code, _, diag := invoke("build", "--format", "html"); code != 0 {
		t.Fatal(diag)
	}
	checkPage(t, "resume-modern.pdf", "previous")

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	doc, err := loadDocument("resume.yaml")
	if err != nil {
		t.Fatal(err)
	}
	w := config.Defaults(".")
	files, _ := planBuilds(w, nil, true)
	if err := prepareBuilds(ctx, w, doc, files, true); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled PDF render returned %d outputs, error %v", len(files), err)
	}
}

func TestWriteOutput(t *testing.T) {
	buildFixture(t)
	const path = "web/resume.html"
	for _, s := range []string{"old", "new"} {
		if err := writeOutput(path, []byte(s)); err != nil {
			t.Fatal(err)
		}
		checkPage(t, path, s)
	}
	buildFile(t, "web/other", "untouched")
	if err := checkOutput(path, "./web/resume.html"); err == nil {
		t.Fatal("overwrote input")
	}
	checkPage(t, path, "new")
	checkPage(t, "web/other", "untouched")
	if err := writeOutput("web", nil); err == nil {
		t.Fatal("replaced directory")
	}
	if files, err := os.ReadDir("web"); err != nil || len(files) != 2 {
		t.Fatal(files, err)
	}
}

func TestMarkdownBuildFormats(t *testing.T) {
	buildFixture(t)
	buildFile(t, "config.yaml", "templates: {default: modern-md}\noutput: {directory: web}\nbuilds: [{name: test, template: modern-md, formats: [md]}]")
	buildFile(t, "resume.yaml", "basics: {name: Alex, summary: '**Go**'}")
	buildFile(t, "other.json", `{"basics":{"name":"Robin"}}`)
	build := func(args ...string) {
		t.Helper()
		if code, _, diag := invoke(append([]string{"build"}, args...)...); code != 0 {
			t.Fatal(diag)
		}
	}
	build()
	checkPage(t, "web/resume-modern-md.md", "# Alex")
	if entries, err := os.ReadDir("web"); err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
	t.Setenv("MYRESUME_OUTPUT_FORMATS", "html")
	build("other.json", "--format", "html")
	checkPage(t, "web/other-modern-md.html", "<h1>Robin</h1>")
	checkPage(t, "web/resume-modern-md.md", "# Alex")
	t.Setenv("MYRESUME_TEMPLATES_DEFAULT", "modern")
	t.Setenv("MYRESUME_OUTPUT_FORMATS", "pdf")
	build("--format", "md,html", "--template", "modern-md")
	checkPage(t, "web/resume-modern-md.html", "<strong>Go</strong>")
	checkPage(t, "web/resume-modern-md.md", "**Go**")
	if entries, err := os.ReadDir("web"); err != nil || len(entries) != 3 {
		t.Fatal(entries, err)
	}
}

func TestMarkdownBuildFailuresPreserveOutput(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Alex}")
	buildFile(t, "templates/broken/index.md", `{{template "missing" .}}`)
	buildFile(t, "templates/ambiguous/index.md", "md")
	buildFile(t, "templates/ambiguous/index.html", "html")
	buildFile(t, "templates/own/index.md", "# CV")
	buildFile(t, "templates/own/components/resume-own.md", "original")
	for _, file := range []string{"resume-modern-md.md", "resume-modern.html", "resume-modern-md.pdf"} {
		buildFile(t, file, "original")
	}
	for _, tc := range []struct{ name, formats, want string }{
		{"modern", "html,md", "modern"},
		{"modern-md", "md,pdf", "myresume setup"},
		{"broken", "md,html", "template"},
		{"ambiguous", "html", "index.md"},
		{"own", "md,html", "overwrite input"},
	} {
		if tc.name == "own" {
			t.Setenv("MYRESUME_OUTPUT_DIRECTORY", "templates/own/components")
		}
		code, out, diag := invoke("build", "--format", tc.formats, "--template", tc.name)
		if code == 0 || out != "" || !strings.Contains(diag, tc.want) || tc.name == "modern" && !strings.Contains(diag, "md") {
			t.Errorf("%s: %d %q %q", tc.name, code, out, diag)
		}
		for _, file := range []string{"resume-modern-md.md", "resume-modern.html", "resume-modern-md.pdf", "templates/own/components/resume-own.md"} {
			if data, err := os.ReadFile(file); err != nil || string(data) != "original" {
				t.Fatalf("%s changed %s: %q %v", tc.name, file, data, err)
			}
		}
	}
	if _, err := os.Stat("templates/own/components/resume-own.html"); !os.IsNotExist(err) {
		t.Fatal("unexpected output", err)
	}
}

func TestMarkdownTemplateIsBuildOnly(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Alex}")
	buildFile(t, "config.yaml", "templates: {default: modern-md}\nbuilds: [{name: text, template: modern-md, formats: [md]}]\npublications: [{slug: /cv, resume: resume.yaml}]")
	for _, args := range [][]string{{"site", "--output", "web"}, {"serve", "--port", occupiedPort(t)}} {
		if code, _, diag := invoke(args...); code == 0 || !strings.Contains(diag, "modern-md") {
			t.Fatal(args, code, diag)
		}
	}
}
