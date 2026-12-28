package chromium

import (
	"bytes"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRendererMissing(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	if _, err := PDF(t.Context(), nil); !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("expected setup hint, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".myresume")); !os.IsNotExist(err) {
		t.Fatal("modified user home")
	}
}

func TestPDFIntegration(t *testing.T) {
	if os.Getenv("MYRESUME_TEST_PDF") != "1" {
		t.Skip("requires installed renderer")
	}
	temp := filepath.Join(t.TempDir(), "CV met spaties #1")
	if err := os.Mkdir(temp, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMP", temp)
	t.Setenv("TEMP", temp)
	t.Setenv("TMPDIR", temp)
	css := base64.StdEncoding.EncodeToString([]byte("@media print { p { break-before: page } }"))
	html := `<!doctype html><link rel="stylesheet" href="data:text/css;base64,` + css + `"><h1>Alex Example</h1><p>Experience</p>`
	pdf, err := PDF(t.Context(), []byte(html))
	if err != nil {
		t.Fatal(err)
	}
	if !Available() {
		t.Fatal("PDF export changed the managed installation")
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) || len(pdf) < 1000 {
		t.Fatal("invalid PDF")
	}
	if !bytes.Contains(pdf, []byte("/Count 2")) {
		t.Fatal("expected the embedded print stylesheet to force a second page")
	}
	entries, err := os.ReadDir(temp)
	if err != nil || len(entries) != 0 {
		t.Fatalf("temporary files remain: %v %v", entries, err)
	}
}
