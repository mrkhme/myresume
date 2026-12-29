package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/workspace"
)

func TestAddBuildPreservesConfig(t *testing.T) {
	cleanEnv(t)
	dir := t.TempDir()
	if _, err := workspace.Init(dir, nil, nil); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	orig := strings.ReplaceAll(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n", "\r\n")
	writeConfig(t, dir, orig)
	if err := os.Chmod(path, 0640); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("MYRESUME_OUTPUT_DIRECTORY", "temporary")
	w, err := Load(t.TempDir(), path, map[string]string{"resume.default": "override.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	b := Build{Name: "website", Template: "classic", Formats: []string{"html", "pdf"}}
	if err := w.AddBuild(b); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	want := strings.Replace(orig, "  # - name: markdown", "  - name: website\r\n    template: classic\r\n    formats: [html, pdf]\r\n  # - name: markdown", 1)
	if err != nil || string(got) != want {
		t.Fatalf("%v: %q", err, got)
	}
	if after, err := os.Stat(path); err != nil || before.Mode() != after.Mode() {
		t.Fatal(after, err)
	}
}

func TestAddBuildStyles(t *testing.T) {
	cleanEnv(t)
	const item = "{name: default, template: modern, formats: [html]}"
	for _, orig := range []string{
		"builds: [" + item + "] # comment ]",
		"{builds: [" + item + "], publications: []}",
		"builds: [\r\n  " + item + ", # ]\r\n]\r\n",
		"builds:\n- " + item,
		"builds:\n    - " + item + " # note\n...\n",
		"builds:\n    - " + item + "\n# note\npublications: []",
	} {
		dir := t.TempDir()
		path := writeConfig(t, dir, orig)
		w, err := Load(dir, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		b := Build{Name: "é: a # b", Template: "ascii", Formats: []string{"txt", "md"}, Filename: "2026"}
		if err := w.AddBuild(b); err != nil {
			t.Fatal(orig, err)
		}
		got, err := Load(dir, "", nil)
		if err != nil || !reflect.DeepEqual(got.Builds, append(w.Builds, b)) {
			t.Fatal(path, err)
		}
		if strings.HasSuffix(orig, "\n") != strings.HasSuffix(string(got.original), "\n") {
			t.Fatalf("changed newline %q", got.original)
		}
	}
}

func TestAddBuildRejectsUnsafeChanges(t *testing.T) {
	cleanEnv(t)
	dir := t.TempDir()
	b := Build{Name: "website", Template: "classic", Formats: []string{"pdf"}}
	if err := Defaults(dir).AddBuild(b); err == nil {
		t.Fatal("missing config accepted")
	}
	const orig = "builds: [{name: default, template: modern, formats: [html]}]\n"
	path := writeConfig(t, dir, orig)
	w, err := Load(dir, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	check := func(b Build, want string) {
		t.Helper()
		if err := w.AddBuild(b); err == nil {
			t.Fatal("unsafe addition accepted")
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Fatal(string(got), err)
		}
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
			t.Fatal(entries, err)
		}
	}
	check(w.Builds[0], orig)
	check(Build{Template: "classic", Formats: []string{"pdf"}}, orig)
	check(Build{Name: "other", Template: "classic", Formats: []string{"pdf"}, Filename: "../cv"}, orig)
	if err := os.Chmod(path, 0400); err != nil {
		t.Fatal(err)
	}
	check(b, orig)
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	const changed = orig + "# concurrent edit\n"
	writeConfig(t, dir, changed)
	check(b, changed)
}
