package cli

import (
	"os"
	"strings"
	"testing"
)

func TestManageBuilds(t *testing.T) {
	buildFixture(t)
	add := []string{"build", "add", "tekst", "--template", "modern-md", "--format", "md,html", "--filename", "profiel"}
	for _, args := range [][]string{{"build", "list"}, add} {
		if code, _, diag := invoke(args...); code != 1 || !strings.Contains(diag, "config.yaml") {
			t.Fatal(args, code, diag)
		}
	}
	buildFile(t, "cv/config.yaml", "resume: {default: resumes/cv.nl.yaml}\nbuilds: [{name: web, template: modern, formats: [html,pdf]}]")
	if code, _, diag := invoke(append(add, "-c", "cv/config.yaml")...); code != 0 {
		t.Fatal(diag)
	}
	code, out, diag := invoke("build", "list", "-q", "-c", "cv/config.yaml")
	if code != 0 || diag != "" || strings.Join(strings.Fields(out), " ") != "NAME TEMPLATE FORMATS FILENAME web modern html,pdf cv.nl-modern tekst modern-md md,html profiel" {
		t.Fatal(code, out, diag)
	}
	if entries, err := os.ReadDir("cv"); err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
	buildFile(t, "list.yaml", "basics: {name: Ada}")
	if code, _, diag := invoke("build", "list.yaml", "--format", "html", "-c", "cv/config.yaml"); code != 0 {
		t.Fatal(diag)
	}
	checkPage(t, "cv/list-modern.html", "Ada")
}

func TestAddBuildFailures(t *testing.T) {
	buildFixture(t)
	const data = "builds: [{name: web, template: modern, formats: [html]}]"
	buildFile(t, "config.yaml", data)
	for _, args := range [][]string{
		{"x"}, {"x", "--template", "modern"}, {"x", "--format", "html"}, {"x", "--template", "missing", "--format", "html"},
		{"web", "--template", "modern-md", "--format", "md"}, {"x", "--template", "modern", "--format", "md"},
		{"x", "--template", "modern", "--format", "html"}, {"x", "--template", "modern", "--format", "pdf", "--filename", "../bad"},
		{"x", "--template", "modern", "--format", "pdf", "--filename="}, {"x", "--template", "modern", "--format", "pdf,pdf"},
	} {
		if code, out, diag := invoke(append([]string{"build", "add"}, args...)...); code != 1 || out != "" || diag == "" {
			t.Fatal(args, code, out, diag)
		}
		if got, err := os.ReadFile("config.yaml"); err != nil || string(got) != data {
			t.Fatal(args, string(got), err)
		}
	}
	if code, _, diag := invoke("build", "add", "paper", "--template", "modern", "--format", "pdf"); code != 0 {
		t.Fatal(diag)
	}
}
