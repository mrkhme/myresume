package server

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLiveReload(t *testing.T) {
	w := workspace(t)
	w.Publications[0].Path = "/download"
	w.Publications[0].Download = false
	other := w.Publications[1].Path
	calls := 0
	s, err := New(w, func(_ context.Context, print []byte) ([]byte, error) {
		calls++
		return print, nil
	}, true, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	update := func() {
		t.Helper()
		if err := s.update(w, true); err != nil {
			t.Fatal(err)
		}
	}
	version := func(path string) string {
		t.Helper()
		get := request(s, "GET", path)
		head := request(s, "HEAD", path)
		id := get.Header().Get(versionHeader)
		if get.Code != 200 || id == "" || head.Code != 200 || head.Body.Len() != 0 || head.Header().Get(versionHeader) != id {
			t.Fatal(path, get.Code, head.Code, get.Header(), head.Header())
		}
		if !strings.Contains(get.Body.String(), id) || strings.Count(get.Body.String(), "location.reload()") != 1 {
			t.Fatal("missing or duplicate script", path)
		}
		return id
	}
	first, second := version("/download"), version(other)
	pdf := request(s, "GET", other+"/download")
	if pdf.Code != 200 || pdf.Header().Get(versionHeader) != "" || strings.Contains(pdf.Body.String(), "location.reload()") {
		t.Fatal("watch affected print")
	}
	write(t, w.Publications[0].Resume, "basics: {name: Jo}")
	update()
	changed := version("/download")
	if first == changed || second != version(other) {
		t.Fatal("expected only the edited publication to change")
	}
	write(t, w.Publications[0].Resume, "basics: [")
	update()
	if r := request(s, "HEAD", "/download"); r.Code != 503 || r.Header().Get(versionHeader) != "" {
		t.Fatal(r.Code, r.Header())
	}
	write(t, w.Publications[0].Resume, "basics: {name: Jo}")
	update()
	if changed == version("/download") || second != version(other) || request(s, "GET", other+"/download").Code != 200 || calls != 1 {
		t.Fatal("expected a new version after recovery and the unrelated PDF cache to survive")
	}
	w.Publications[0].ExpiresAt = time.Now().Add(-time.Hour)
	update()
	if request(s, "HEAD", "/download").Code != 404 {
		t.Fatal("expired page still available")
	}
	w.Publications = w.Publications[1:]
	w.Publications[0].Path = "/"
	update()
	probe := httptest.NewRequest("HEAD", "/download", nil)
	probe.Header.Set(versionHeader, changed)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, probe)
	if rec.Code != 404 || calls != 1 {
		t.Fatal("probe reached a replacement download", rec.Code, calls)
	}
}

func TestNoLiveReload(t *testing.T) {
	w := workspace(t)
	w.Publications[1].Template = "ascii"
	for _, watch := range []bool{false, true} {
		s, err := New(w, nil, false, nil, watch)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range w.Publications {
			get := request(s, "GET", p.Path)
			want := watch && p.Template == "modern"
			if get.Code != 200 || (get.Header().Get(versionHeader) != "") != want || strings.Contains(get.Body.String(), "location.reload()") != want {
				t.Fatal(p.Template, watch, get.Code, get.Header())
			}
		}
	}
}
