package server

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
)

func write(t *testing.T, name, data string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func workspace(t *testing.T) config.Workspace {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("USERPROFILE", dir)
	t.Setenv("HOME", dir)
	var w config.Workspace
	w.Templates.Directory = filepath.Join(dir, "templates")
	w.Server.Cache = true
	for _, item := range []struct{ name, route string }{{"Alex", "/dev"}, {"Sam", "/0dbeaf2e-8e22-498d-ac22-d6b0464c5c37"}} {
		cv := filepath.Join(dir, item.name+".yaml")
		write(t, cv, "basics: {name: "+item.name+"}")
		w.Publications = append(w.Publications, config.Publication{Path: item.route, Template: "modern", Resume: cv, Download: true})
	}
	return w
}

func request(s *Server, method, route string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, route, nil)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, r)
	return rec
}

func start(t *testing.T, w config.Workspace, calls *atomic.Int32) *Server {
	t.Helper()
	s, err := New(w, func(_ context.Context, b []byte) ([]byte, error) { calls.Add(1); return b, nil }, true, log.New(io.Discard, "", 0), false)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestExpiry(t *testing.T) {
	w := workspace(t)
	boundary := time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC)
	w.Publications[0].ExpiresAt = boundary
	var calls atomic.Int32
	s := start(t, w, &calls)
	now := boundary.Add(-time.Nanosecond)
	s.now = func() time.Time { return now }
	if request(s, "GET", "/dev/download").Code != 200 || calls.Load() != 1 {
		t.Fatal("expected a PDF before expiry")
	}
	now = boundary
	for _, path := range []string{"/dev", "/dev/download"} {
		for _, method := range []string{"GET", "HEAD"} {
			r := request(s, method, path)
			if r.Code != 404 || strings.Contains(r.Body.String(), "Alex") || r.Header().Get("Content-Disposition") != "" {
				t.Errorf("%s %s: %d", method, path, r.Code)
			}
		}
	}
	if calls.Load() != 1 || request(s, "GET", w.Publications[1].Path).Code != 200 {
		t.Fatal("unexpected PDF generation or effect on another publication")
	}
	w.Publications[0].Path = "/"
	s = start(t, w, &calls)
	s.now = func() time.Time { return boundary }
	s.pdf = nil // An expired download must never access the renderer.
	for _, path := range []string{"/", "/download"} {
		if request(s, "GET", path).Code != 404 {
			t.Errorf("expired route available: %s", path)
		}
	}
}

func TestWatchExpiry(t *testing.T) {
	w := workspace(t)
	var calls atomic.Int32
	s := start(t, w, &calls)
	now := time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	other := w.Publications[1].Path + "/download"
	if request(s, "GET", other).Code != 200 {
		t.Fatal("expected second PDF")
	}
	for _, step := range []struct {
		end  time.Time
		want int
	}{{now, 404}, {now.AddDate(0, 0, 2), 200}, {now, 404}} {
		w.Publications[0].ExpiresAt = step.end
		if err := s.update(w, true); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"/dev", "/dev/download"} {
			if got := request(s, "GET", path).Code; got != step.want {
				t.Errorf("%s: got %d, want %d", path, got, step.want)
			}
		}
		if request(s, "GET", other).Code != 200 {
			t.Fatal("second publication unavailable")
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("unexpected PDF count %d", calls.Load())
	}
	w.Publications[1].Path = "/dev/download"
	if s.update(w, true) == nil {
		t.Fatal("expired route must still reserve its download path")
	}
}

func TestRoutes(t *testing.T) {
	w := workspace(t)
	var calls atomic.Int32
	s := start(t, w, &calls)
	for _, tc := range []struct{ route, want string }{
		{"/dev", "Alex"}, {w.Publications[1].Path, "Sam"},
	} {
		r := request(s, "GET", tc.route)
		if r.Code != 200 || !strings.Contains(r.Body.String(), tc.want) || !strings.HasPrefix(r.Header().Get("Content-Type"), "text/html") {
			t.Errorf("GET %s: %d", tc.route, r.Code)
		}
	}
	for _, route := range []string{"/", "/download", "/dev/", "/config.yaml", "/resume.yaml", "/dev/../config.yaml", "/Alex.yaml", "/templates/modern/index.html"} {
		if r := request(s, "GET", route); r.Code != 404 {
			t.Errorf("%s: %d", route, r.Code)
		}
	}
	if r := request(s, "POST", "/dev"); r.Code != 405 {
		t.Errorf("POST %d", r.Code)
	}
	if r := request(s, "HEAD", "/dev"); r.Code != 200 || r.Body.Len() != 0 {
		t.Errorf("HEAD %d", r.Code)
	}
	if calls.Load() != 0 {
		t.Fatal("generated PDF before download")
	}
}

func TestTextPublication(t *testing.T) {
	w := workspace(t)
	p := &w.Publications[0]
	p.Path, p.Template = "/retro", "ascii"
	p.ExpiresAt = time.Now().Add(time.Hour)
	write(t, p.Resume, "basics: {name: Zoë}")
	doc := map[string]any{"basics": map[string]any{"name": "Zoë"}}
	build, err := render.PrepareBuild(p.Template, w.Templates.Directory, p.Resume, doc, []string{"txt", "pdf"})
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	s := start(t, w, &calls)
	for _, method := range []string{"GET", "HEAD"} {
		r := request(s, method, p.Path)
		h := r.Header()
		if r.Code != 200 || h.Get("Content-Type") != "text/plain; charset=utf-8" || h.Get("Content-Length") != strconv.Itoa(len(build.Text)) || h.Get("Content-Disposition") != "" {
			t.Fatal(method, r.Code, h)
		}
		if method == "GET" && !bytes.Equal(r.Body.Bytes(), build.Text) || method == "HEAD" && r.Body.Len() != 0 {
			t.Fatal(method, r.Body.String())
		}
	}
	if !strings.Contains(request(s, "GET", w.Publications[1].Path).Body.String(), "Download PDF") || calls.Load() != 0 {
		t.Fatal("expected HTML button and no PDF rendering")
	}
	for range 2 {
		r := request(s, "GET", "/retro/download")
		if r.Code != 200 || !bytes.Equal(r.Body.Bytes(), build.Print) || calls.Load() != 1 {
			t.Fatal("expected cached print view")
		}
	}
	write(t, p.Resume, "basics: {name: Joël}")
	if err := s.update(w, true); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{p.Path, "/retro/download"} {
		if !strings.Contains(request(s, "GET", path).Body.String(), "Joël") {
			t.Fatal("stale response", path)
		}
	}
	s.now = func() time.Time { return p.ExpiresAt }
	if request(s, "GET", p.Path).Code != 404 || request(s, "GET", "/retro/download").Code != 404 {
		t.Fatal("expired text publication available")
	}
	p.ExpiresAt = time.Time{}
	p.Template = "modern"
	if err := s.update(w, true); err != nil {
		t.Fatal(err)
	}
	r := request(s, "GET", p.Path)
	if r.Header().Get("Content-Type") != "text/html; charset=utf-8" || !strings.Contains(r.Body.String(), "Download PDF") {
		t.Fatal("expected HTML after template switch")
	}
}

func TestTextWithoutPDF(t *testing.T) {
	w := workspace(t)
	w.Publications[0].Template = "unicode"
	for _, enabled := range []bool{true, false} {
		w.Publications[0].Download = enabled
		s, err := New(w, func(context.Context, []byte) ([]byte, error) {
			return nil, errors.New("no Chromium")
		}, false, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		want := 404
		if enabled {
			want = 503
		}
		if request(s, "GET", "/dev").Code != 200 || request(s, "GET", "/dev/download").Code != want {
			t.Fatal("unexpected download status", enabled)
		}
	}
}

func TestInvalidRoutes(t *testing.T) {
	w := workspace(t)
	w.Publications[0].Download = false
	for _, paths := range [][2]string{{"/", "/download"}, {"/dev/download", "/dev"}, {"/dev", "/dev"}, {"/a/../b", "/dev"}, {"/b/", "/dev"}, {"relative", "/dev"}, {"/path?query", "/dev"}} {
		w.Publications[0].Path = paths[0]
		w.Publications[1].Path = paths[1]
		if _, err := New(w, nil, false, nil, false); err == nil {
			t.Errorf("accepted %v", paths)
		}
	}
}

func TestWatchDownloads(t *testing.T) {
	w := workspace(t)
	var calls atomic.Int32
	s := start(t, w, &calls)
	other := DownloadPath(w.Publications[1].Path)
	for _, step := range []struct {
		enabled bool
		status  int
		renders int32
	}{{true, 200, 2}, {false, 404, 2}, {true, 200, 3}} {
		w.Publications[0].Download = step.enabled
		if err := s.update(w, true); err != nil {
			t.Fatal(err)
		}
		r := request(s, "GET", "/dev")
		if r.Code != 200 || !strings.Contains(r.Body.String(), "Alex") || strings.Contains(r.Body.String(), "Download PDF") != step.enabled {
			t.Errorf("unexpected HTML with download=%t", step.enabled)
		}
		for _, method := range []string{"HEAD", "GET"} {
			r := request(s, method, "/dev/download")
			if r.Code != step.status || !step.enabled && (strings.Contains(r.Body.String(), "Alex") || r.Header().Get("Content-Disposition") != "") {
				t.Errorf("%s download=%t: %d", method, step.enabled, r.Code)
			}
		}
		if request(s, "GET", other).Code != 200 || calls.Load() != step.renders {
			t.Fatalf("download=%t: expected unaffected second PDF and %d total renders, got %d", step.enabled, step.renders, calls.Load())
		}
	}
	w.Publications[0].Download = false
	write(t, w.Publications[0].Resume, "broken: [")
	if err := s.update(w, true); err != nil || request(s, "GET", "/dev/download").Code != 404 {
		t.Fatal("unavailable publication must keep its download disabled", err)
	}
}

func TestConcurrentDownloads(t *testing.T) {
	w := workspace(t)
	w.Publications[0].Path = "/"
	var calls atomic.Int32
	s := start(t, w, &calls)
	write(t, w.Publications[0].Resume, "basics: {name: Moved}")
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			r := request(s, "GET", "/download")
			if r.Code != 200 || !strings.Contains(r.Body.String(), "Alex") || r.Header().Get("Content-Type") != "application/pdf" || !strings.Contains(r.Header().Get("Content-Disposition"), ".pdf") {
				t.Error("wrong PDF version or headers")
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 || !strings.Contains(request(s, "GET", "/").Body.String(), "Alex") {
		t.Error("snapshot or cache changed")
	}
}

func TestNoCache(t *testing.T) {
	w := workspace(t)
	w.Server.Cache = false
	var calls atomic.Int32
	s := start(t, w, &calls)
	for range 2 {
		request(s, "GET", "/dev/download")
	}
	if calls.Load() != 2 {
		t.Error("cached despite server.cache=false")
	}
}

func TestRetryDownload(t *testing.T) {
	w := workspace(t)
	var logs strings.Builder
	var ready bool
	s, err := New(w, func(_ context.Context, b []byte) ([]byte, error) {
		if !ready {
			return nil, errors.New("run myresume setup")
		}
		return b, nil
	}, false, log.New(&logs, "", 0), false)
	if err != nil {
		t.Fatal(err)
	}
	r := request(s, "GET", "/dev/download")
	if r.Code != 503 || strings.Contains(r.Body.String(), "setup") || !strings.Contains(logs.String(), "myresume setup") {
		t.Error("missing renderer diagnostic")
	}
	if r := request(s, "GET", "/dev"); r.Code != 200 || strings.Contains(r.Body.String(), "Download PDF") {
		t.Error("expected HTML without download link")
	}
	ready = true
	if request(s, "GET", "/dev/download").Code != 200 {
		t.Error("cached failure")
	}
}

func TestWatchDefaultPublication(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("MYRESUME_SERVER_DOWNLOAD", "")
	t.Setenv("MYRESUME_RESUME_DEFAULT", "")
	t.Setenv("MYRESUME_TEMPLATES_DEFAULT", "")
	t.Setenv("MYRESUME_TEMPLATES_DIRECTORY", "")
	write(t, filepath.Join(dir, "resume.yaml"), "basics: {name: Anne}")
	load := func() (config.Workspace, error) { return config.Load(dir, "", nil) }
	w, err := load()
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(w, func(context.Context, []byte) ([]byte, error) {
		return nil, errors.New("missing renderer")
	}, false, log.New(io.Discard, "", 0), true)
	if err != nil {
		t.Fatal(err)
	}
	if request(s, "GET", "/download").Code != 503 {
		t.Fatal("expected unavailable download")
	}
	if r := request(s, "GET", "/"); r.Code != 200 || !strings.Contains(r.Body.String(), "Anne") {
		t.Fatal("missing default CV")
	}
	write(t, filepath.Join(dir, "other.yaml"), "basics: {name: Jo}")
	for _, step := range []struct {
		data                  string
		root, download, other int
	}{
		{"resume: {default: other.yaml}\nserver: {download: false}", 200, 404, 404},
		{"publications: []", 404, 404, 404},
		{"publications: [{slug: /other, resume: other.yaml}]", 404, 404, 200},
		{"resume: {default: other.yaml}", 200, 503, 404},
	} {
		write(t, filepath.Join(dir, "config.yaml"), "builds: [{name: default, template: modern, formats: [html]}]\n"+step.data)
		if err := s.refresh(load); err != nil {
			t.Fatal(err)
		}
		for path, want := range map[string]int{"/": step.root, "/download": step.download, "/other": step.other, "/resume.yaml": 404, "/config.yaml": 404} {
			r := request(s, "GET", path)
			if r.Code != want || (want == 200 && !strings.Contains(r.Body.String(), "Jo")) {
				t.Errorf("%s %s: got %d, want %d with updated routes", step.data, path, r.Code, want)
			}
		}
	}
}

func TestWatch(t *testing.T) {
	w := workspace(t)
	var calls atomic.Int32
	s := start(t, w, &calls)
	load := func() (config.Workspace, error) { return w, nil }
	for _, p := range w.Publications {
		request(s, "GET", p.Path+"/download")
	}
	write(t, w.Publications[0].Resume, "basics: {name: Anne}")
	if err := s.refresh(load); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 || !strings.Contains(request(s, "GET", "/dev").Body.String(), "Anne") {
		t.Fatal("expected new HTML and no new PDF")
	}
	for _, p := range w.Publications {
		request(s, "GET", p.Path+"/download")
	}
	if calls.Load() != 3 {
		t.Fatal("expected one cache miss")
	}
	w.Publications[0].Path = "/new"
	if err := s.refresh(load); err != nil {
		t.Fatal(err)
	}
	if request(s, "GET", "/dev").Code != 404 || request(s, "GET", "/new").Code != 200 {
		t.Fatal("route change not applied")
	}
	if err := s.refresh(func() (config.Workspace, error) { return w, errors.New("broken config") }); err == nil || request(s, "GET", "/new").Code != 503 {
		t.Fatal("invalid configuration must not serve old data")
	}
	if err := s.refresh(load); err != nil || request(s, "GET", "/new").Code != 200 {
		t.Fatal("failed to restore valid configuration")
	}
}

func TestWatchFeedback(t *testing.T) {
	for _, level := range []slog.Level{slog.LevelDebug, slog.LevelError} {
		w := workspace(t)
		var calls atomic.Int32
		s := start(t, w, &calls)
		var logs strings.Builder
		s.logger = log.New(&logs, "", 0)
		s.Level = level
		s.LogDetails()
		if calls.Load() != 0 {
			t.Fatal("startup rendered a PDF")
		}
		private := w.Publications[1].Path
		for range 2 {
			request(s, "GET", private+"/download")
		}
		reload := func() {
			t.Helper()
			for range 2 {
				if err := s.refresh(func() (config.Workspace, error) { return w, nil }); err != nil {
					t.Fatal(err)
				}
			}
		}
		cv := w.Publications[1].Resume
		write(t, cv, "basics: {name: Secret}")
		w.Server.Port++
		reload()
		write(t, cv, "basics: {name: [Secret]}")
		reload()
		write(t, cv, "basics: {name: Secret}")
		reload()
		w.Publications[1].Path = "/other"
		reload()
		for range 2 {
			s.refresh(func() (config.Workspace, error) { return w, errors.New("bad config") })
		}
		reload()
		out := logs.String()
		if strings.Contains(out, private) || strings.Contains(out, "Secret") || strings.Contains(out, `Publication "/dev"`) {
			t.Fatal(out)
		}
		for _, want := range []string{`Publication "/[private]" unavailable`, "Publications unavailable"} {
			if strings.Count(out, want) != 1 {
				t.Fatalf("want one %q in %s", want, out)
			}
		}
		for _, want := range []string{"cache hit", "cache miss", "PDF cache cleared", "updated", "Restart", `"/[private]" restored`, "removed", "added", "Publications restored"} {
			count := 1
			if level == slog.LevelError {
				count = 0
			}
			if strings.Count(out, want) != count {
				t.Fatalf("want %d %q in %s", count, want, out)
			}
		}
	}
}

func TestWatchComponents(t *testing.T) {
	w := workspace(t)
	w.Publications[0].Template = "personal"
	dir := filepath.Join(w.Templates.Directory, "personal")
	components := filepath.Join(dir, "components")
	if err := os.MkdirAll(components, 0700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "index.html"), `{{template "header" .}}`)
	header := filepath.Join(components, "header.html")
	write(t, header, `{{define "header"}}One{{end}}`)
	var calls atomic.Int32
	s := start(t, w, &calls)
	other := w.Publications[1].Path + "/download"
	request(s, "GET", other)
	check := func(status int, content string, wantCalls int32) {
		t.Helper()
		if err := s.refresh(func() (config.Workspace, error) { return w, nil }); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"/dev", "/dev/download"} {
			r := request(s, "GET", path)
			want := content
			if path == "/dev" {
				want = string(withControls([]byte(content), path, true, ""))
			}
			if r.Code != status || (status == 200 && r.Body.String() != want) {
				t.Fatalf("%s: got %d %q, want %d %q", path, r.Code, r.Body.String(), status, want)
			}
		}
		if request(s, "GET", other).Code != 200 || calls.Load() != wantCalls {
			t.Fatalf("expected unaffected second PDF and %d total renders, got %d", wantCalls, calls.Load())
		}
	}
	check(200, "One", 2)
	write(t, header, `{{define "header"}}Two{{end}}`)
	check(200, "Two", 3)
	check(200, "Two", 3)
	extra := filepath.Join(components, "extra.html")
	write(t, extra, "{{")
	check(503, "", 3)
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	check(200, "Two", 4)
	if err := os.Remove(header); err != nil {
		t.Fatal(err)
	}
	check(503, "", 4)
	write(t, header, `{{define "header"}}Three{{end}}`)
	check(200, "Three", 5)
}

func TestWatchAssetsAndErrors(t *testing.T) {
	w := workspace(t)
	w.Publications[0].Template = "personal"
	dir := filepath.Join(w.Templates.Directory, "personal")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "index.html"), `<link href="{{style "cv.css"}}"><img src="{{asset "logo.gif"}}">{{.basics.name}}`)
	write(t, filepath.Join(dir, "cv.css"), "body{}")
	write(t, filepath.Join(dir, "logo.gif"), "GIF89a1")
	var calls atomic.Int32
	s := start(t, w, &calls)
	load := func() (config.Workspace, error) { return w, nil }
	refresh := func() {
		t.Helper()
		if err := s.refresh(load); err != nil {
			t.Fatal(err)
		}
	}
	other := w.Publications[1].Path + "/download"
	request(s, "GET", other)
	for _, change := range []struct{ name, data string }{{"cv.css", "body{color:red}"}, {"logo.gif", "GIF89a2"}, {"index.html", "Version two"}} {
		prev := request(s, "GET", "/dev").Body.String()
		write(t, filepath.Join(dir, change.name), change.data)
		refresh()
		r := request(s, "GET", "/dev")
		if r.Code != 200 || r.Body.String() == prev {
			t.Fatalf("missed %s", change.name)
		}
	}
	write(t, filepath.Join(dir, "print.html"), "Print {{.basics.name}}")
	refresh()
	if r := request(s, "GET", "/dev/download"); r.Body.String() != "Print Alex" {
		t.Fatal("did not detect print template")
	}
	write(t, w.Publications[0].Resume, "bad: [")
	refresh()
	if request(s, "GET", "/dev").Code != 503 || request(s, "GET", other).Code != 200 || calls.Load() != 2 {
		t.Fatal("bad CV affected unrelated PDF")
	}
	write(t, w.Publications[0].Resume, "basics: {name: Jo}")
	refresh()
	if r := request(s, "GET", "/dev/download"); r.Body.String() != "Print Jo" {
		t.Fatal("did not recover from invalid CV")
	}
}
