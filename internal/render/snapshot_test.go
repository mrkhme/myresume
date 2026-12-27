package render

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/resume"
)

func TestPrint(t *testing.T) {
	home := isolate(t)
	dir := t.TempDir()
	screen := filepath.Join(home, "modern", "index.html")
	printPath := filepath.Join(home, "modern", "print.html")
	put(t, screen, "web")
	s, err := Prepare("modern", dir, "cv.yaml", nil)
	if err != nil || string(s.HTML) != "web" || string(s.Print) != "web" {
		t.Fatalf("fallback: %+v %v", s, err)
	}
	for _, p := range []string{"cv.yaml", filepath.Join(dir, "modern", "index.html"), filepath.Join(dir, "modern", "index.md"),
		filepath.Join(home, "modern", "index.md"), screen, printPath} {
		if !slices.Contains(s.Dependencies, p) {
			t.Errorf("missing dependency %s", p)
		}
	}
	put(t, printPath, "paper")
	s, err = Prepare("modern", dir, "cv.yaml", nil)
	if err != nil || string(s.HTML) != "web" || string(s.Print) != "paper" {
		t.Fatalf("print: %+v %v", s, err)
	}
	put(t, printPath, "{{")
	if _, err := Prepare("modern", dir, "cv.yaml", nil); err == nil {
		t.Error("accepted invalid print.html")
	}
	if _, err := PrepareHTML("modern", dir, "cv.yaml", nil); err != nil {
		t.Fatalf("unnecessary print failure: %v", err)
	}
}

func TestTemplateTypes(t *testing.T) {
	home, dir := isolate(t), t.TempDir()
	put(t, filepath.Join(home, "modern", "index.html"), "user")
	md := filepath.Join(dir, "modern", "index.md")
	put(t, md, "local")
	var s Snapshot
	if data, err := s.lookup("modern", dir); err != nil || string(data) != "local" || s.Type != "md" || s.TemplatePath != md {
		t.Fatalf("local choice: %+v %v", s, err)
	}
	if _, err := PrepareHTML("modern", dir, "", nil); err == nil {
		t.Fatal("used a lower-priority HTML template for publication")
	}
	put(t, filepath.Join(dir, "modern", "index.html"), "duplicate")
	if _, err := PrepareHTML("modern", dir, "", nil); err == nil || !strings.Contains(err.Error(), "index.md") ||
		!strings.Contains(err.Error(), "index.html") || !strings.Contains(err.Error(), filepath.Dir(md)) {
		t.Fatalf("expected ambiguity error, got %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "modern-md", "index.md"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := s.lookup("modern-md", dir); err == nil {
		t.Fatal("ignored invalid entry point")
	}
}

func TestMarkdownStarter(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	doc := map[string]any{
		"basics":    map[string]any{"name": "Alex", "summary": "**Designer**"},
		"work":      []any{map[string]any{"name": "Studio", "position": "Lead"}},
		"education": []any{map[string]any{"institution": "Academy"}},
		"skills":    []any{map[string]any{"name": "Typography"}, map[string]any{"name": "Design"}},
	}
	const want = "# Alex\n\n## Profile\n\n**Designer**\n\n## Experience\n\n### Lead\n\nStudio\n\n## Education\n\n### Academy\n\n## Skills\n\n- Typography\n- Design\n"
	for _, name := range []string{"blocks", "flat", "modern-md"} {
		if name != "modern-md" {
			if err := Init(dir, name, "md", name == "flat"); err != nil {
				t.Fatal(err)
			}
		}
		check := func(cv map[string]any, expected string) {
			t.Helper()
			s, err := PrepareBuild(name, dir, "", cv, []string{"md"})
			if err != nil || strings.ReplaceAll(string(s.Markdown), "\r\n", "\n") != expected {
				t.Fatalf("%s: %q, %v", name, s.Markdown, err)
			}
		}
		check(doc, want)
		check(map[string]any{"work": []any{map[string]any{"custom": "hidden"}}}, "# CV\n")
	}
}

func TestComponents(t *testing.T) {
	home, dir := isolate(t), t.TempDir()
	root := filepath.Join(dir, "demo")
	components := filepath.Join(root, "components")
	header := filepath.Join(components, "header.html")
	title := filepath.Join(components, "title.html")
	put(t, filepath.Join(root, "index.html"), `web {{template "header" .}}`)
	put(t, filepath.Join(root, "print.html"), `paper {{template "header" .}}`)
	put(t, title, `{{define "title"}}{{.name}}{{end}}`)
	put(t, header, `{{define "header"}}<h1>{{template "title" .}}</h1>{{end}}`)
	put(t, filepath.Join(components, "nested", "ignore.html"), "{{")
	put(t, filepath.Join(components, "notes.txt"), "{{")
	put(t, filepath.Join(home, "demo", "components", "ignore.html"), "{{")
	s, err := Prepare("demo", dir, "", map[string]any{"name": "A&B"})
	if err != nil {
		t.Fatal(err)
	}
	if string(s.HTML) != "web <h1>A&amp;B</h1>" || string(s.Print) != "paper <h1>A&amp;B</h1>" {
		t.Fatalf("web %q print %q", s.HTML, s.Print)
	}
	if !slices.Equal(s.ComponentPaths, []string{header, title}) ||
		!slices.Contains(s.Dependencies, header) || !slices.Contains(s.Dependencies, title) {
		t.Fatalf("components %v dependencies %v", s.ComponentPaths, s.Dependencies)
	}
	put(t, header, "{{")
	if _, err := PrepareHTML("demo", dir, "", nil); err == nil || !strings.Contains(err.Error(), "header.html") {
		t.Fatalf("expected syntax error naming component, got %v", err)
	}
}

func TestAssets(t *testing.T) {
	isolate(t)
	dir, cv := t.TempDir(), t.TempDir()
	source := filepath.Join(cv, "cv.yaml")
	doc := map[string]any{"basics": map[string]any{"image": "photo.png"}}
	if err := resume.Validate(doc); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "demo", "index.html"), `<link rel="stylesheet" href="{{style "cv.css"}}"><img src="{{image .basics.image}}"><img src="{{asset "photo.png"}}">`)
	files := map[string]string{
		filepath.Join(cv, "photo.png"):          "\x89PNG\r\n\x1a\nphoto",
		filepath.Join(dir, "demo", "photo.png"): "\x89PNG\r\n\x1a\nlogo",
		filepath.Join(dir, "demo", "cv.css"):    "body { color: red }",
	}
	for path, body := range files {
		put(t, path, body)
	}
	s, err := Prepare("demo", dir, source, doc)
	if err != nil {
		t.Fatal(err)
	}
	for path, body := range files {
		if !slices.Contains(s.Dependencies, path) || !strings.Contains(string(s.HTML), base64.StdEncoding.EncodeToString([]byte(body))) {
			t.Errorf("missing %s: %s", path, s.HTML)
		}
	}
	site, err := PrepareSite("demo", dir, source, doc)
	if err != nil || len(site.Assets) != 3 {
		t.Fatal(site.Assets, err)
	}
	for name, want := range map[string]string{"assets/1.css": "body { color: red }", "assets/2.png": "\x89PNG\r\n\x1a\nphoto", "assets/3.png": "\x89PNG\r\n\x1a\nlogo"} {
		if !strings.Contains(string(site.HTML), name) || string(site.Assets[name]) != want {
			t.Errorf("missing %s in %s", name, site.HTML)
		}
	}
	modern, err := Prepare("modern", dir, source, doc)
	if err != nil || !bytes.Contains(modern.HTML, []byte(`<img alt="" src="data:image/png;base64,`)) {
		t.Fatalf("missing modern photo: %v", err)
	}
	put(t, filepath.Join(cv, "photo.png"), "secret")
	if _, err := Prepare("modern", dir, source, doc); err == nil {
		t.Error("embedded a text file as an image")
	}
	for _, remote := range []string{"https://example.invalid/a.png", `\\host\share\a.png`, "//host/share/a.png"} {
		doc["basics"] = map[string]any{"image": remote}
		s, err := Prepare("modern", dir, source, doc)
		if err != nil || bytes.Contains(s.HTML, []byte("<img")) {
			t.Errorf("remote image %q: %v", remote, err)
		}
	}
}

func TestExampleGolden(t *testing.T) {
	isolate(t)
	doc := map[string]any{"basics": map[string]any{"name": "Alex Example", "label": "Software Engineer"}, "work": []any{map[string]any{"name": "Example Studio", "position": "Developer", "startDate": "2024-01"}}}
	s, err := PrepareHTML("modern", t.TempDir(), "cv.yaml", doc)
	if err != nil {
		t.Fatal(err)
	}
	_, body, ok := strings.Cut(string(s.HTML), "<body>")
	expected, err := os.ReadFile(filepath.Join("testdata", "example.golden"))
	if err != nil {
		t.Fatal(err)
	}
	normalize := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	if !ok || normalize(body) != normalize(string(expected)) {
		t.Errorf("unexpected body:\n%s", body)
	}
}
