package server

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestWatchCSSAssets(t *testing.T) {
	w := workspace(t)
	w.Publications[0].Template = "personal"
	dir := filepath.Join(w.Templates.Directory, "personal")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "index.html"), `<link href="{{style "screen.css"}}">`)
	write(t, filepath.Join(dir, "print.html"), `<link href="{{style "print.css"}}">`)
	write(t, filepath.Join(dir, "screen.css"), "body{background:url(bg.gif)}")
	write(t, filepath.Join(dir, "print.css"), "@font-face{font-family:CV;src:url(cv.woff)}")
	image, font := filepath.Join(dir, "bg.gif"), filepath.Join(dir, "cv.woff")
	write(t, image, "GIF89a1")
	write(t, font, "wOFF1")
	var calls atomic.Int32
	s := start(t, w, &calls)
	other := DownloadPath(w.Publications[1].Path)
	check := func(t *testing.T, status int, renders int32) (string, string) {
		t.Helper()
		if err := s.update(w, true); err != nil {
			t.Fatal(err)
		}
		page := request(s, "GET", "/dev")
		pdf := request(s, "GET", "/dev/download")
		if page.Code != status || pdf.Code != status || request(s, "GET", other).Code != 200 || calls.Load() != renders {
			t.Fatalf("page %d, PDF %d, renders %d, want %d and %d renders", page.Code, pdf.Code, calls.Load(), status, renders)
		}
		return page.Body.String(), pdf.Body.String()
	}
	page, pdf := check(t, 200, 2)
	write(t, image, "GIF89a2")
	page2, pdf2 := check(t, 200, 3)
	if page2 == page || pdf2 != pdf {
		t.Fatal("expected only the screen contents to change")
	}
	write(t, font, "wOFF2")
	page3, pdf3 := check(t, 200, 4)
	if page3 != page2 || pdf3 == pdf2 {
		t.Fatal("expected only the print contents to change")
	}
	if err := os.Remove(font); err != nil {
		t.Fatal(err)
	}
	check(t, 503, 4)
	write(t, font, "wOFF1")
	check(t, 200, 5)
	check(t, 200, 5)

	t.Run("symlink with identical contents", func(t *testing.T) {
		outside := filepath.Join(t.TempDir(), "copy.woff")
		write(t, outside, "wOFF1")
		if err := os.Remove(font); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, font); err != nil {
			t.Skip(err)
		}
		check(t, 503, 5)
	})
}
