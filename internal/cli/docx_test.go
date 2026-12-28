package cli

import (
	"archive/zip"
	"os"
	"strings"
	"testing"
)

func TestWordBuilds(t *testing.T) {
	buildFixture(t)
	for _, args := range [][]string{
		{"template", "init", "brief", "--type", "docx", "--flat"},
		{"template", "init", "copy", "--from", "classic-docx"},
		{"init", "."},
		{"build", "--template", "copy", "--format", "docx"},
		{"build", "--template", "brief", "--format", "docx"},
		{"build", "add", "word", "--template", "modern-docx", "--format", "docx"},
		{"build", "add", "classic", "--template", "classic-docx", "--format", "docx", "--filename", "profile"},
		{"doctor"}, {"build", "--name", "word"}, {"build"},
	} {
		if code, _, diag := invoke(args...); code != 0 {
			t.Fatal(args, diag)
		}
	}
	for _, file := range []string{"resume-copy.docx", "resume-brief.docx", "resume-modern-docx.docx", "profile.docx"} {
		z, err := zip.OpenReader(file)
		if err != nil {
			t.Fatal(err)
		}
		z.Close()
	}
	for _, args := range [][]string{
		{"build", "--template", "brief"}, {"build", "--template", "brief", "--format", "pdf"},
		{"build", "--template", "modern-md", "--format", "docx"}, {"build", "--format", "docx"},
		{"site", "--template", "brief", "--output", "web"},
		{"template", "init", "brief", "--type", "docx"},
		{"template", "init", "extra", "--from", "modern-docx", "--type", "docx"},
	} {
		if code, _, diag := invoke(args...); code == 0 || diag == "" {
			t.Fatal(args, diag)
		}
	}
	t.Setenv("MYRESUME_TEMPLATES_DEFAULT", "brief")
	if code, _, diag := invoke("serve", "--port", occupiedPort(t)); code != 1 || !strings.Contains(diag, "brief") {
		t.Fatal(code, diag)
	}
	buildFile(t, "templates/brief/index.html", "other")
	for _, args := range [][]string{{"template", "list"}, {"build", "--template", "brief", "--format", "docx"}} {
		if code, _, diag := invoke(args...); code != 1 || !strings.Contains(diag, "index.docx") || !strings.Contains(diag, "index.html") {
			t.Fatal(args, diag)
		}
	}
}

func TestWordFailurePreservesAllBuilds(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Private}")
	buildFile(t, "config.yaml", `builds:
 - {name: web, template: modern, formats: [html]}
 - {name: word, template: brief, formats: [docx]}`)
	buildFile(t, "templates/brief/index.docx", "bad")
	for _, file := range []string{"resume-modern.html", "resume-brief.docx"} {
		buildFile(t, file, "old")
	}
	for _, cmd := range []string{"doctor", "build"} {
		if code, out, diag := invoke(cmd); code != 1 || !strings.Contains(diag, "brief") || strings.Contains(out+diag, "Private") {
			t.Fatal(code, out, diag)
		}
		for _, file := range []string{"resume-modern.html", "resume-brief.docx"} {
			if data, err := os.ReadFile(file); err != nil || string(data) != "old" {
				t.Fatal(file, err)
			}
		}
	}
}
