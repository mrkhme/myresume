package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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

func TestBuild(t *testing.T) {
	buildFixture(t)
	if code, out, _ := invoke("build", "--help"); code != 0 || !strings.Contains(out, "HTML only") {
		t.Fatal(out)
	}
	if code, _, diag := invoke("init", ".", "--example"); code != 0 {
		t.Fatal(diag)
	}
	if code, out, diag := invoke("build"); code != 0 || !strings.Contains(out, "index.html") {
		t.Fatal(code, out, diag)
	}
	checkPage(t, "dist/index.html", "Alex Example")
	buildFile(t, "cv/config.yaml", "resume:\n  default: missing.yml\noutput:\n  directory: web\n  formats: [pdf]\ntemplates:\n  default: own\n")
	buildFile(t, "cv/templates/own/index.html", "<p>{{.basics.name}}</p>")
	buildFile(t, "other.json", "{\"basics\":{\"name\":\"Fiction & Co\"}}")
	args := []string{"build", "-c", "cv/config.yaml", "other.json"}
	if code, _, diag := invoke(args...); code != 0 {
		t.Fatal(diag)
	}
	checkPage(t, "cv/web/index.html", "<p>Fiction &amp; Co</p>")
	buildFile(t, "cv/templates/own/index.html", "{{")
	buildFile(t, "bad.yaml", "skills: [{level: 4}]")
	for _, a := range [][]string{args, {"build", "bad.yaml"}, {"build", "-c", "cv/config.yaml"}, {"build", "a", "b"}, {"build", " "}} {
		if code, out, diag := invoke(a...); code == 0 || out != "" || diag == "" {
			t.Errorf("%v: %d %q %q", a, code, out, diag)
		}
	}
	checkPage(t, "cv/web/index.html", "<p>Fiction &amp; Co</p>")
	checkPage(t, "dist/index.html", "Alex Example")
}

func TestWriteOutput(t *testing.T) {
	buildFixture(t)
	const path = "web/index.html"
	for _, s := range []string{"old", "new"} {
		if err := writeOutput(path, []byte(s)); err != nil {
			t.Fatal(err)
		}
		checkPage(t, path, s)
	}
	buildFile(t, "web/other", "untouched")
	if err := writeOutput(path, []byte("bad"), "./web/index.html"); err == nil {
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
