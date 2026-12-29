package importer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOCRSelection(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	target := filepath.Join(t.TempDir(), "cv.yaml")
	for _, tc := range []struct{ path, want string }{
		{"cv.docx", "requires a PDF"},
		{fixturePDF(t, false, pdfWork, pdfScan, ""), "page 2: install Tesseract"},
	} {
		_, err := Import(t.Context(), tc.path, target, Options{OCR: true})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("want %q, got %v", tc.want, err)
		}
		if _, err = os.Stat(target); !os.IsNotExist(err) {
			t.Fatal("unexpected partial import")
		}
	}
	if _, err := Import(t.Context(), fixturePDF(t, false, pdfWork, ""), target, Options{OCR: true}); err != nil {
		t.Fatal(err)
	}
}

func TestOCRWords(t *testing.T) {
	for _, pair := range []struct{ heading, role string }{{"Werkervaring", "Analist bij Alfa"}, {"Experience", "Analyst at Alfa"}} {
		tsv := "5\t1\t1\t1\t1\t1\t30\t10\t120\t10\t98\t" + pair.heading + "\n" +
			"5\t1\t1\t1\t2\t1\t30\t40\t120\t10\t80\t" + pair.role + "\n" +
			"5\t1\t1\t1\t2\t2\t250\t40\t50\t10\t79.9\t2017\n"
		cv, notes := recognize(ocrBlocks(tsv, 2))
		if !strings.Contains(fmt.Sprint(cv), "Alfa") || strings.Contains(fmt.Sprint(cv), "2017") || len(notes) != 2 || !strings.Contains(strings.Join(notes, " "), "2017") || !strings.Contains(strings.Join(notes, " "), "page 2") {
			t.Fatalf("%v %v", cv, notes)
		}
		if got := ocrBlocks(strings.Replace(tsv, "79.9", "NaN", 1), 2); got != nil {
			t.Fatal("accepted invalid confidence")
		}
	}
}

func TestOCRFailures(t *testing.T) {
	for step, want := range []string{"nld", "Poppler", "OCR failed"} {
		run := func(_ context.Context, _ string, _ io.Reader, _ int64, name string, args ...string) ([]byte, error) {
			if args[0] == "--list-langs" {
				if step == 0 {
					return []byte("eng\n"), nil
				}
				return []byte("eng\r\nnld\r\n"), nil
			}
			if name == "pdftoppm" {
				if strings.Join(args[:4], " ") != "-f 3 -l 3" {
					t.Fatal(args)
				}
				if step == 2 {
					return []byte("image"), nil
				}
			}
			return nil, errors.New("secret")
		}
		_, err := runOCR(t.Context(), t.TempDir(), nil, 3, run)
		if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "secret") {
			t.Fatal(err)
		}
	}
}

func TestOCRCommand(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if _, err = ocrCommand(t.Context(), dir, nil, 1, exe, "-test.list=TestOCR"); err == nil {
		t.Fatal("accepted excess output")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = ocrCommand(ctx, dir, nil, 128, exe, "-test.list=TestOCR"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	for _, key := range []string{"TMP", "TEMP", "TMPDIR"} {
		t.Setenv(key, dir)
	}
	ctx, stop := context.WithTimeout(t.Context(), time.Nanosecond)
	defer stop()
	<-ctx.Done()
	if _, err = scanPage(ctx, nil, 1); err == nil {
		t.Fatal("ignored timeout")
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
		t.Fatalf("temporary files: %v %v", entries, err)
	}
}
