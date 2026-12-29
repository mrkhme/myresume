package server

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/mrkhme/myresume/internal/render"
)

func TestDownloadLink(t *testing.T) {
	w := workspace(t)
	w.Publications[0].Path = "/"
	w.Publications[1].Path = "/team/cv"
	w.Publications[1].Template = "custom"
	dir := filepath.Join(w.Templates.Directory, "custom")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	const fragment = "<p>Example</p>"
	write(t, filepath.Join(dir, "index.html"), fragment)
	var calls atomic.Int32
	s := start(t, w, &calls)
	for path, href := range map[string]string{"/": "/download", "/team/cv": "/team/cv/download"} {
		get := request(s, "GET", path)
		head := request(s, "HEAD", path)
		body := get.Body.String()
		if get.Code != 200 || head.Code != 200 || head.Body.Len() != 0 || head.Header().Get("Content-Length") != strconv.Itoa(len(body)) || calls.Load() != 0 {
			t.Fatal(path, get.Code, head.Code, head.Header(), calls.Load())
		}
		if strings.Count(body, "Download PDF") != 1 || !strings.Contains(body, `href="`+href+`"`) || !strings.Contains(body, "@media print") {
			t.Fatal("missing or incorrect link", path)
		}
	}
	if got := request(s, "GET", "/team/cv/download").Body.String(); got != fragment {
		t.Fatal("print changed", got)
	}
	for _, prepare := range []func(string, string, string, map[string]any) (render.Snapshot, error){render.PrepareHTML, render.PrepareSite} {
		page, err := prepare("custom", w.Templates.Directory, w.Publications[1].Resume, nil)
		if err != nil || string(page.HTML) != fragment {
			t.Fatal("export changed", err, string(page.HTML))
		}
	}
}

func TestDownloadMarkup(t *testing.T) {
	const before = "  <body><script>let s = '</body>';</script><!-- </body> -->"
	const after = "\n</BODY>\n</HTML>\n"
	got := string(withControls([]byte(before+after), `/a & "é"`, true, ""))
	if !strings.HasPrefix(got, before) || !strings.HasSuffix(got, after) || !strings.Contains(got, `href="/a%20&amp;%20%22%C3%A9%22/download"`) {
		t.Fatal(got)
	}
}
