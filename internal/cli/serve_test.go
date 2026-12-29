package cli

import (
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/config"
)

func TestServe(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("MYRESUME_SERVER_PORT", "8081")
	t.Setenv("MYRESUME_SERVER_HOST", "127.0.0.1")
	if err := os.WriteFile("config.yaml", []byte("builds: [{name: default, template: modern, formats: [html]}]\nserver: {port: 8082}\npublications: []"), 0600); err != nil {
		t.Fatal(err)
	}
	// An occupied port lets us verify the selected address without starting a server.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"serve", "--port", "0"}, "server.port"},
		{[]string{"serve", "--port", "65536"}, "server.port"},
		{[]string{"serve", "extra"}, "extra"},
		{[]string{"serve", "a", "b"}, "at most 1"},
		{[]string{"serve", " "}, "resume.default"},
		{[]string{"serve", "--host="}, "server.host"},
		{[]string{"serve", "--template="}, "templates.default"},
		{[]string{"serve", "--slug=/dev"}, "--slug"},
		{[]string{"serve", "dev.yaml", "--slug="}, "invalid publication path"},
		{[]string{"serve", "dev.yaml", "--slug=/../dev"}, "invalid publication path"},
		{[]string{"serve", "--watch", "--port", port}, ln.Addr().String()},
	} {
		code, out, diag := invoke(tc.args...)
		if code == 0 || out != "" || !strings.Contains(diag, tc.want) {
			t.Errorf("%v: %d %q %q", tc.args, code, out, diag)
		}
	}
	code, out, diag := invoke("serve", "--help")
	if code != 0 || !strings.Contains(out, "--port") || !strings.Contains(out, "--watch") || !strings.Contains(out, "server.download") || diag != "" {
		t.Errorf("%d %q %q", code, out, diag)
	}
}

func TestServeSelection(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	const file = "cv/config.yaml"
	const first = `builds: [{name: default, template: modern, formats: [html]}]
server: {download: true, cache: false}
publications:
  - {slug: /one, resume: old.yaml, template: ascii, expires: "2020-01-01", download: false}
`
	const both = first + "  - {slug: /two, resume: two.yaml, template: unicode}\n"
	buildFile(t, file, first)
	load := func(args ...string) config.Workspace {
		t.Helper()
		cmd := serveCommand(nil)
		cmd.Flags().StringP("config", "c", "", "")
		if err := cmd.ParseFlags(append([]string{"-c", file}, args...)); err != nil {
			t.Fatal(err)
		}
		w, err := loadServe(cmd, dir, cmd.Flags().Args())
		if err != nil {
			t.Fatal(err)
		}
		return w
	}
	w := load("--slug=/new")
	p := w.Publications[0]
	if p.Path != "/new" || p.Download || p.Template != "ascii" || p.Resume != filepath.Join(dir, "cv", "old.yaml") || p.ExpiresAt.Format(time.DateOnly) != "2020-01-02" || w.Server.Cache {
		t.Fatal(p)
	}
	buildFile(t, file, both)
	if code, _, diag := invoke("serve", "-c", file, "--slug=/new"); code == 0 || !strings.Contains(diag, "--slug") {
		t.Fatal(code, diag)
	}
	w = load("dev.yaml", "--cache")
	if len(w.Publications) != 1 || w.Publications[0] != (config.Publication{Path: "/", Resume: filepath.Join(dir, "dev.yaml"), Template: "modern", Download: true}) || !w.Server.Cache {
		t.Fatal(w.Publications)
	}
	t.Setenv("MYRESUME_SERVER_HOST", "0.0.0.0")
	t.Setenv("MYRESUME_SERVER_DOWNLOAD", "false")
	t.Setenv("MYRESUME_SERVER_CACHE", "true")
	t.Setenv("MYRESUME_TEMPLATES_DEFAULT", "ascii")
	w = load("--template=modern", "--download", "--cache=false", "--host=127.0.0.1")
	if len(w.Publications) != 2 || w.Server.Host != "127.0.0.1" || w.Server.Cache {
		t.Fatal(w.Server, w.Publications)
	}
	for _, pub := range w.Publications {
		if !pub.Download || pub.Template != "modern" {
			t.Fatal(pub)
		}
	}
	t.Setenv("MYRESUME_SERVER_DOWNLOAD", "true")
	w = load("dev.yaml", "--slug=/team/dev", "--download=false", "--template=modern")
	if len(w.Publications) != 1 || w.Publications[0] != (config.Publication{Path: "/team/dev", Resume: filepath.Join(dir, "dev.yaml"), Template: "modern"}) {
		t.Fatal(w.Publications)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != both {
		t.Fatal("configuration changed", err)
	}
}

func TestServeStatus(t *testing.T) {
	const private = "/0dbeaf2e-8e22-498d-ac22-d6b0464c5c37"
	w := config.Defaults(t.TempDir())
	w.Server.Host = "0.0.0.0"
	w.Publications = append(w.Publications,
		config.Publication{Path: "/developer", Template: "local", Download: true, ExpiresAt: time.Now().Add(48 * time.Hour)},
		config.Publication{Path: private, Template: "modern", Download: true},
		config.Publication{Path: "/old", Template: "modern", Download: true, ExpiresAt: time.Now().Add(-time.Hour)},
	)
	var out strings.Builder
	f := feedback{out: &out, level: slog.LevelDebug}
	f.serveStatus(w, "0.0.0.0:8080", true, true)
	for _, want := range []string{"all interfaces", "No file", "modern", "local", "active through", "expired", "Append /download", "on demand", "PDF /download", "/developer/download", "[private]/download", "PDF cache", "Watch", "every second", chromium.Version} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %s: %s", want, out.String())
		}
	}
	for _, secret := range []string{private, "/old/download", "//download", "Tip:"} {
		if strings.Contains(out.String(), secret) {
			t.Errorf("unexpected %s: %s", secret, out.String())
		}
	}
	out.Reset()
	f.level = slog.LevelInfo
	f.interactive = true
	w.Publications[0].Template = "ascii"
	f.serveStatus(w, "0.0.0.0:8080", false, false)
	if !strings.Contains(out.String(), "myresume setup") || !strings.Contains(out.String(), "ascii") || strings.Contains(out.String(), "HTML") || strings.Contains(out.String(), "/download") || strings.Count(out.String(), "Tip:") != 1 {
		t.Fatal(out.String())
	}
	for _, publications := range [][]config.Publication{nil, w.Publications[3:]} {
		out.Reset()
		w.Publications = publications
		f.serveStatus(w, "0.0.0.0:8080", true, true)
		if !strings.Contains(out.String(), "No active publications") || strings.Contains(out.String(), "/download") {
			t.Fatal(out.String())
		}
	}
}

func TestServeDownloadStatus(t *testing.T) {
	w := config.Defaults(t.TempDir())
	w.Publications = []config.Publication{
		{Path: "/a", Template: "modern"},
		{Path: "/b", Template: "modern", Download: true},
		{Path: "/expired", Template: "modern", Download: true, ExpiresAt: time.Now().Add(-time.Hour)},
	}
	var out strings.Builder
	f := feedback{out: &out}
	f.serveStatus(w, "localhost:8080", false, true)
	if !strings.Contains(out.String(), "PDF downloads disabled") || !strings.Contains(out.String(), "/b/download") || strings.Contains(out.String(), "/a/download") {
		t.Fatal(out.String())
	}
	w.Publications[1].Download = false
	for _, available := range []bool{true, false} {
		out.Reset()
		f.serveStatus(w, "localhost:8080", false, available)
		if !strings.Contains(out.String(), "Disabled for all active publications") || strings.Contains(out.String(), "/download") || strings.Contains(out.String(), "myresume setup") {
			t.Fatal(out.String())
		}
	}
}
