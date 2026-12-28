package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSite(t *testing.T) {
	buildFixture(t)
	buildFile(t, "config.yaml", "builds: [{name: x, template: modern, formats: [pdf]}]\n")
	buildFile(t, "resume.yaml", "basics: {name: Example}")
	buildFile(t, "cv.yaml", "basics: {image: photo.png, summary: '**Go**'}")
	buildFile(t, "templates/own/index.html", `<link href="{{style "cv.css"}}"><img src="{{image .basics.image}}">{{markdown .basics.summary}}`)
	buildFile(t, "templates/own/print.html", "{{")
	buildFile(t, "templates/own/cv.css", "body {color: red}")
	buildFile(t, "photo.png", "\x89PNG\r\n\x1a\nphoto")
	if code, out, diag := invoke("site", "--output", "web"); code != 0 || !strings.Contains(out, "index.html") {
		t.Fatal(code, out, diag)
	}
	checkPage(t, "web/index.html", "Example")
	if code, out, diag := invoke("site", "cv.yaml", "--template", "own", "--output", "new/site", "--quiet"); code != 0 || out != "" {
		t.Fatal(code, out, diag)
	}
	moved := filepath.Join(t.TempDir(), "moved")
	if err := os.Rename("new/site", moved); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"assets/1.css", "assets/2.png", "<strong>Go</strong>"} {
		checkPage(t, filepath.Join(moved, "index.html"), part)
	}
	checkPage(t, filepath.Join(moved, "assets/1.css"), "color: red")
	checkPage(t, filepath.Join(moved, "assets/2.png"), "photo")
	if entries, err := os.ReadDir(moved); err != nil || len(entries) != 2 {
		t.Fatal(entries, err)
	}
	if entries, err := os.ReadDir(filepath.Join(moved, "assets")); err != nil || len(entries) != 2 {
		t.Fatal(entries, err)
	}
	buildFile(t, "templates/own/index.html", `{{asset "missing.png"}}`)
	for _, args := range [][]string{{"site"}, {"site", "--output", " "}, {"site", "cv.yaml", "--output", "web"}, {"site", "cv.yaml", "--template", "own", "--output", "bad"}, {"site", "missing.yaml", "--output", "bad"}} {
		if code, out, diag := invoke(args...); code == 0 || out != "" || diag == "" {
			t.Fatal(args, code, out, diag)
		}
	}
	checkPage(t, "web/index.html", "Example")
	if _, err := os.Stat("bad"); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
