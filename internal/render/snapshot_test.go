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
	for _, p := range []string{"cv.yaml", filepath.Join(dir, "modern", "index.html"), screen, printPath} {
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
