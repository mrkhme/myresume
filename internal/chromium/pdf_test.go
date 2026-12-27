package chromium

import (
	"bytes"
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
	pdf, err := PDF(t.Context(), []byte("<!doctype html><html><body><h1>Alex Example</h1></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) || len(pdf) < 1000 {
		t.Fatal("invalid PDF")
	}
	entries, err := os.ReadDir(temp)
	if err != nil || len(entries) != 0 {
		t.Fatalf("temporary files remain: %v %v", entries, err)
	}
}
