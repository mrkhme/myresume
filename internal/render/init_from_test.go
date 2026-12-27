package render

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestInitFrom(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	doc := map[string]any{
		"basics":    map[string]any{"name": "Alex", "summary": "**Designer**"},
		"work":      []any{map[string]any{"name": "Studio", "position": "Lead", "startDate": "2022"}},
		"projects":  []any{map[string]any{"name": "Portfolio", "endDate": "2025"}},
		"education": []any{map[string]any{"institution": "Academy"}},
		"skills":    []any{map[string]any{"name": "Typography"}},
	}
	check := func(path string, want ...string) {
		t.Helper()
		got, err := fs.Glob(os.DirFS(path), "*")
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("%s: got %v, want %v, error %v", path, got, want, err)
		}
	}
	render := func(name string) Snapshot {
		t.Helper()
		s, err := Prepare(name, dir, "", doc)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	builtin := render("modern")
	_, style, _ := strings.Cut(string(builtin.HTML), "<style>")
	css, _, _ := strings.Cut(style, "</style>")
	body := func(page []byte) string {
		_, content, _ := strings.Cut(string(page), "<body>")
		return strings.TrimSpace(content)
	}
	for _, name := range []string{"blocks", "flat"} {
		flat := name == "flat"
		md := name + "-md"
		if err := InitFrom(dir, name, "modern", flat); err != nil {
			t.Fatal(err)
		}
		if err := InitFrom(dir, md, "modern-md", flat); err != nil {
			t.Fatal(err)
		}
		if flat {
			check(filepath.Join(dir, name), "index.html", "style.css")
			check(filepath.Join(dir, md), "index.md")
		} else {
			check(filepath.Join(dir, name), "components", "index.html", "style.css")
			check(filepath.Join(dir, name, "components"), "awards.html", "certificates.html", "education.html", "header.html",
				"interests.html", "languages.html", "objective.html", "projects.html", "publications.html", "references.html",
				"shared.html", "skills.html", "summary.html", "volunteer.html", "work.html")
			check(filepath.Join(dir, md), "components", "index.md")
			check(filepath.Join(dir, md, "components"), "education.md", "header.md", "skills.md", "summary.md", "work.md")
		}
		local := render(name)
		if body(local.HTML) != body(builtin.HTML) || !bytes.Equal(local.Print, local.HTML) {
			t.Errorf("%s: screen or print output differs", name)
		}
		site, err := PrepareSite(name, dir, "", doc)
		if err != nil || !bytes.Contains(local.HTML, []byte("data:text/css;base64,")) ||
			strings.TrimSpace(string(site.Assets["assets/1.css"])) != strings.TrimSpace(css) {
			t.Fatalf("%s: stylesheet differs: %v", name, err)
		}
		for _, cv := range []map[string]any{doc, {"skills": doc["skills"]}} {
			want, err := PrepareBuild("modern-md", dir, "", cv, []string{"md"})
			if err != nil {
				t.Fatal(err)
			}
			got, err := PrepareBuild(md, dir, "", cv, []string{"md"})
			if err != nil || !bytes.Equal(got.Markdown, want.Markdown) {
				t.Errorf("%s: got %q, want %q, error %v", md, got.Markdown, want.Markdown, err)
			}
		}
	}
	put(t, filepath.Join(dir, "blocks", "components", "work.html"), `{{define "work"}}Edited{{end}}`)
	put(t, filepath.Join(dir, "blocks", "style.css"), "body { color: red }")
	edited, err := PrepareSite("blocks", dir, "", doc)
	if err != nil || !bytes.Contains(edited.HTML, []byte("Edited")) || string(edited.Assets["assets/1.css"]) != "body { color: red }" {
		t.Fatalf("local edits not applied: %v", err)
	}
	if !bytes.Equal(render("modern").HTML, builtin.HTML) {
		t.Error("local edits changed the built-in template")
	}
}
