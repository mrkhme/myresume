package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTemplatesList(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	t.Setenv("MYRESUME_TEMPLATES_DIRECTORY", "")
	t.Chdir(cwd)
	check := func(want string) {
		t.Helper()
		code, out, diag := invoke("templates", "list")
		if code != 0 || diag != "" || strings.Join(strings.Fields(out), " ") != "NAME VERSION SOURCE "+want {
			t.Fatalf("got %d %q %q", code, out, diag)
		}
	}
	check("modern 1.0.0 builtin")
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
	check("brief - user modern 2.0 workspace")
	if code, _, _ := invoke("templates", "list", "extra"); code == 0 {
		t.Error("accepted extra argument")
	}
}
