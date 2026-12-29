package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/render"
	"github.com/mrkhme/myresume/internal/resume"
)

func TestTemplateInitOutput(t *testing.T) {
	buildFixture(t)
	const source = "resume.yaml"
	buildFile(t, source, `basics: {name: Alex, summary: "**Designer**"}
work: [{name: Studio, position: Lead}]
education: [{institution: Academy}]
skills: [{name: Typography}]
`)
	doc, err := resume.Load(source)
	if err != nil {
		t.Fatal(err)
	}
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	var html, site, css string
	for _, name := range []string{"blocks", "flat"} {
		create := []string{"template", "init", name}
		if name == "flat" {
			create = append(create, "--flat")
		}
		for _, args := range [][]string{create, {"build", "--format", "html", "--template", name}, {"site", "--template", name, "--output", name}} {
			if code, _, diag := invoke(args...); code != 0 {
				t.Fatal(args, diag)
			}
		}
		built := read("resume-" + name + ".html")
		page := read(name + "/index.html")
		style := read(name + "/assets/1.css")
		for _, value := range []string{"Alex", "**Designer**", "Studio", "Academy", "Typography"} {
			if !strings.Contains(built, value) || !strings.Contains(page, value) {
				t.Errorf("%s missing %s", name, value)
			}
		}
		if !strings.Contains(built, "data:text/css;base64,") || !strings.Contains(page, "assets/1.css") || style == "" || style != read("templates/"+name+"/style.css") {
			t.Errorf("%s: incorrect stylesheet", name)
		}
		snapshot, err := render.Prepare(name, "templates", source, doc)
		if err != nil || string(snapshot.Print) != built {
			t.Fatalf("%s: print differs from build: %v", name, err)
		}
		if name == "flat" && (built != html || page != site || style != css) {
			t.Error("flat and component outputs differ")
		}
		html, site, css = built, page, style
	}
}

func TestTemplateInit(t *testing.T) {
	buildFixture(t)
	const config = "builds: [{name: default, template: modern, formats: [html]}]\ntemplates: {directory: designs, default: modern}\n"
	buildFile(t, "cv/config.yaml", config)
	buildFile(t, "templates/modern/index.md", "local")
	for _, args := range [][]string{
		{"template", "init", "blocks"},
		{"template", "init", "flat", "--type", "html", "--flat", "--config", "cv/config.yaml"},
		{"template", "init", "compact", "--type", "md"},
		{"template", "init", "brief", "--type", "md", "--flat"},
		{"template", "init", "copy", "--from", "modern"},
		{"template", "init", "single", "--from", "modern", "--flat", "--config", "cv/config.yaml"},
		{"template", "init", "notes", "--from", "modern-md"},
		{"template", "init", "short", "--from", "modern-md", "--flat"},
	} {
		if code, out, diag := invoke(args...); code != 0 || !strings.Contains(out, args[2]) || diag != "" {
			t.Fatal(args, code, out, diag)
		}
	}
	check := func(dir string, want ...string) {
		t.Helper()
		entries, err := fs.Glob(os.DirFS(dir), "*")
		if err != nil || !slices.Equal(entries, want) {
			t.Fatalf("%s: got %v, want %v, error %v", dir, entries, want, err)
		}
	}
	check("templates/blocks", "components", "index.html", "style.css")
	check("templates/blocks/components", "education.html", "header.html", "skills.html", "summary.html", "work.html")
	check("cv/designs/flat", "index.html", "style.css")
	check("templates/compact", "components", "index.md")
	check("templates/compact/components", "education.md", "header.md", "skills.md", "summary.md", "work.md")
	check("templates/brief", "index.md")
	check("templates/copy", "components", "index.html", "style.css")
	checkPage(t, "templates/copy/components/projects.html", ".projects")
	checkPage(t, "templates/modern/index.md", "local")
	check("cv/designs/single", "index.html", "style.css")
	check("templates/notes", "components", "index.md")
	check("templates/short", "index.md")
	if data, err := os.ReadFile("cv/config.yaml"); err != nil || string(data) != config {
		t.Fatal("configuration changed", err)
	}
}

func TestTemplateInitRejectsInvalidTargets(t *testing.T) {
	buildFixture(t)
	for _, args := range [][]string{
		nil, {""}, {"a", "b"}, {"."}, {".."}, {"../escape"}, {"sub/name"}, {`sub\name`}, {" spaced"},
		{"new", "--type", "pdf"}, {"new", "--type="},
		{"--from", "modern"}, {"a", "b", "--from", "modern"}, {"sub/name", "--from", "modern"},
		{"new", "--from="}, {"new", "--from", "unknown"},
		{"new", "--from", "ascii"}, {"new", "--from", "unicode"}, {"new", "--type", "txt"},
		{"new", "--from", "modern", "--type", "html"}, {"new", "--from", "modern-md", "--type", "md"},
	} {
		if code, out, diag := invoke(append([]string{"template", "init"}, args...)...); code == 0 || out != "" || diag == "" {
			t.Fatal(args, code, out, diag)
		}
	}
	if _, err := os.Stat("templates"); !os.IsNotExist(err) {
		t.Fatal("invalid input created a directory", err)
	}
	buildFile(t, "templates/own/index.html", "original")
	buildFile(t, "templates/file", "original")
	for _, name := range []string{"own", "file"} {
		for _, flag := range []string{"--type=html", "--type=md", "--from=modern"} {
			if code, out, diag := invoke("template", "init", name, flag); code == 0 || out != "" || diag == "" {
				t.Fatal(name, flag, code, out, diag)
			}
		}
	}
	if code, out, diag := invoke("template", "init", "new", "--from", "own"); code == 0 || out != "" || diag == "" {
		t.Fatal(code, out, diag)
	}
	if entries, err := os.ReadDir("templates"); err != nil || len(entries) != 2 {
		t.Fatal(entries, err)
	}
	checkPage(t, "templates/file", "original")
	checkPage(t, "templates/own/index.html", "original")
	if entries, err := os.ReadDir("templates/own"); err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
}

func TestTemplateList(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	t.Setenv("MYRESUME_TEMPLATES_DIRECTORY", "")
	t.Chdir(cwd)
	check := func(want string) {
		t.Helper()
		code, out, diag := invoke("template", "list")
		if code != 0 || diag != "" || strings.Join(strings.Fields(out), " ") != "NAME TYPE VERSION SOURCE ascii txt 1.0.0 builtin "+want+" unicode txt 1.0.0 builtin" {
			t.Fatalf("got %d %q %q", code, out, diag)
		}
	}
	check("classic-docx docx 1.0.0 builtin modern html 1.0.0 builtin modern-docx docx 1.0.0 builtin modern-md md 1.0.0 builtin")
	for _, dir := range []string{filepath.Join(home, ".myresume", "templates", "modern"), filepath.Join(home, ".myresume", "templates", "brief"), filepath.Join(cwd, "templates", "modern")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("{{"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(cwd, "templates", "modern", "VERSION"), []byte("2.0\n"), 0600); err != nil {
		t.Fatal(err)
	}
	check("brief html - user classic-docx docx 1.0.0 builtin modern html 2.0 workspace modern-docx docx 1.0.0 builtin modern-md md 1.0.0 builtin")
	buildFile(t, "templates/brief/index.md", "{{")
	buildFile(t, "templates/old-md/index.html", "{{")
	buildFile(t, "templates/ignore/VERSION", "3")
	check("brief md - workspace classic-docx docx 1.0.0 builtin modern html 2.0 workspace modern-docx docx 1.0.0 builtin modern-md md 1.0.0 builtin old-md html - workspace")
	buildFile(t, "templates/brief/index.html", "duplicate")
	if code, out, diag := invoke("template", "list"); code == 0 || out != "" || !strings.Contains(diag, "brief") ||
		!strings.Contains(diag, "index.html") || !strings.Contains(diag, "index.md") {
		t.Fatal(code, out, diag)
	}
	if code, _, _ := invoke("template", "list", "extra"); code == 0 {
		t.Error("accepted extra argument")
	}
	if code, out, diag := invoke("templates", "list"); code == 0 || out != "" || !strings.Contains(diag, "templates") {
		t.Fatal(code, out, diag)
	}
}
