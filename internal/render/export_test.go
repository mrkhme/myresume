package render

import (
	"bytes"
	"html"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/resume"
	"github.com/mrkhme/myresume/internal/workspace"
)

func TestModernMarkdownExample(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	if _, err := workspace.Init(dir, nil, nil); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "resume.yaml")
	doc, err := resume.Load(source)
	if err != nil {
		t.Fatal(err)
	}
	doc["custom"] = "private"
	doc["skills"] = []any{map[string]any{"custom": "private"}}
	s, err := PrepareBuild("modern-md", dir, source, doc, []string{"md"})
	if err != nil {
		t.Fatal(err)
	}
	md := string(s.Markdown)
	if !strings.HasPrefix(md, "# John Doe") || s.HTML != nil || s.Print != nil {
		t.Fatalf("unexpected Markdown-only build: %+v", s)
	}
	for _, field := range []string{"Software Engineer", "Example Studio", "Example University", "Sample College"} {
		if !strings.Contains(md, field) {
			t.Errorf("missing %s in %q", field, md)
		}
	}
	for _, field := range []string{"private", "Awards", "Skills", "<no value>"} {
		if strings.Contains(md, field) {
			t.Errorf("unexpected %s in %q", field, md)
		}
	}
}

func TestMarkdownComponents(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	doc := map[string]any{
		"custom": map[string]any{"motto": "R&D"},
		"work":   []any{map[string]any{"team": "Résumé"}},
	}
	const body = `# {{.custom.motto}}{{range .work}} – {{.team}}{{end}}`
	component := filepath.Join(dir, "modern-md", "components", "work.md")
	put(t, component, `{{define "work"}}`+body+`{{end}}`)
	put(t, filepath.Join(dir, "modern-md", "components", "ignore.html"), "{{")
	put(t, filepath.Join(dir, "modern-md", "index.md"), `{{template "work" .}}`)
	put(t, filepath.Join(dir, "flat", "index.md"), body)
	for _, name := range []string{"modern-md", "flat"} {
		s, err := PrepareBuild(name, dir, "cv.json", doc, []string{"md"})
		if err != nil || string(s.Markdown) != "# R&D – Résumé" {
			t.Fatalf("%s: %s, %v", name, s.Markdown, err)
		}
		if name == "modern-md" && !slices.Contains(s.Dependencies, component) {
			t.Fatalf("missing component dependency: %v", s.Dependencies)
		}
	}
}

func TestMarkdownPages(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	doc := map[string]any{"basics": map[string]any{
		"name":    "**Alex** [Example](https://bad)",
		"label":   "1. Example",
		"summary": "**Go** ![photo](https://image) [bad](javascript:alert) [local](/a) [ok](https://example.org) <https://ok> <script>alert(1)</script>",
	}}
	put(t, filepath.Join(dir, "local", "index.md"), "# {{literal .basics.name}}\n\n{{.basics.summary}}")
	put(t, filepath.Join(dir, "local", "print.html"), "{{")
	put(t, filepath.Join(dir, "local", "style.css"), "unwanted")
	for _, name := range []string{"modern-md", "local"} {
		s, err := PrepareBuild(name, dir, "cv.yaml", doc, []string{"md", "html", "pdf"})
		if err != nil || !bytes.Equal(s.HTML, s.Print) {
			t.Fatalf("%s: inconsistent pages, %v", name, err)
		}
		if strings.Contains(string(s.Markdown), "<script>") != (name == "local") {
			t.Fatalf("%s: unexpected raw HTML handling in %s", name, s.Markdown)
		}
		html := string(s.HTML)
		if name == "modern-md" && !strings.Contains(html, "<p>1. Example</p>") {
			t.Errorf("label rendered as markup: %s", html)
		}
		for _, want := range []string{"<!doctype html>", "<style>", "<h1>**Alex** [Example](https://bad)</h1>", "<strong>Go</strong>", `href="https://example.org"`, `href="https://ok"`} {
			if !strings.Contains(html, want) {
				t.Errorf("%s: missing %s in %s", name, want, html)
			}
		}
		for _, bad := range []string{"<script", "<img", "javascript:", `href="/`, "unwanted", `href="https://bad`} {
			if strings.Contains(html, bad) {
				t.Errorf("%s: unexpected %s in %s", name, bad, html)
			}
		}
	}
}

func TestInvalidMarkdownTemplates(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	doc := map[string]any{"value": "private"}
	for _, src := range []string{"\xff", "{{", `{{.value}}{{index .value 100}}`, `{{printf "%s" "\xff"}}`} {
		put(t, filepath.Join(dir, "modern-md", "index.md"), src)
		s, err := PrepareBuild("modern-md", dir, "", doc, []string{"md"})
		if err == nil || strings.Contains(err.Error(), "private") || s.Markdown != nil {
			t.Errorf("accepted or leaked %q: %v %q", src, err, s.Markdown)
		}
	}
}

func TestFixedTextTemplates(t *testing.T) {
	isolate(t)
	dir := filepath.Join(t.TempDir(), "templates")
	for _, name := range []string{"ascii", "unicode"} {
		if err := InitFrom(dir, "copy", name, false); err == nil || !strings.Contains(err.Error(), "no source") {
			t.Fatal("fixed template copy", err)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatal("created template directory", err)
		}
		if _, err := PrepareSite(name, dir, "", nil); err == nil {
			t.Fatal("site accepted", name)
		}
		if err := CheckFormats(name, dir, []string{"docx"}); err == nil {
			t.Fatal("accepted DOCX output", name)
		}
	}
	put(t, filepath.Join(dir, "unicode", "index.html"), "local")
	if kind, err := TemplateType("unicode", dir); kind != "html" || err != nil {
		t.Fatal(kind, err)
	}
	for _, name := range []string{"unicode", "modern-md", "classic-docx"} {
		if err := CheckFormats(name, dir, []string{"txt"}); err == nil {
			t.Fatal("accepted TXT output", name)
		}
	}
}

func TestTextExports(t *testing.T) {
	isolate(t)
	doc := map[string]any{"basics": map[string]any{"name": "</pre><b> & ````"}}
	s, err := PrepareBuild("unicode", t.TempDir(), "", doc, []string{"txt", "md", "html", "pdf"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(s.Text, []byte("</pre><b> & ````")) ||
		string(s.Markdown) != "`````\n"+string(s.Text)+"`````\n" ||
		!bytes.Contains(s.HTML, []byte("<pre>"+html.EscapeString(string(s.Text))+"</pre>")) ||
		!bytes.Equal(s.HTML, s.Print) {
		t.Fatalf("inconsistent exports: %s\n%s", s.Markdown, s.HTML)
	}
}
