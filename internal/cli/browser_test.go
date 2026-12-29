package cli

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mrkhme/myresume/internal/config"
)

func TestBrowserURL(t *testing.T) {
	pubs := []config.Publication{
		{Path: "/", ExpiresAt: time.Now().Add(-time.Hour)},
		{Path: "/team/Zoë & Co"},
		{Path: "/later"},
		{Path: "/"},
	}
	for _, tc := range []struct {
		ip    string
		count int
		want  string
	}{
		{"127.0.0.1", 0, ""},
		{"127.0.0.1", 1, ""},
		{"0.0.0.0", 3, "http://127.0.0.1:8081/team/Zo%C3%AB%20&%20Co"},
		{"::", 3, "http://[::1]:8081/team/Zo%C3%AB%20&%20Co"},
		{"2001:db8::1", 4, "http://[2001:db8::1]:8081/"},
		{"192.0.2.1", 4, "http://192.0.2.1:8081/"},
	} {
		addr := &net.TCPAddr{IP: net.ParseIP(tc.ip), Port: 8081}
		if got := browserURL(addr, pubs[:tc.count]); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.ip, got, tc.want)
		}
	}
}

func TestBrowserCommand(t *testing.T) {
	const target = "http://127.0.0.1:8081/a&b;$HOME"
	for platform, want := range map[string][]string{
		"windows": {"rundll32", "url.dll,FileProtocolHandler", target},
		"darwin":  {"open", target},
		"linux":   {"xdg-open", target},
	} {
		if got := browserCommand(platform, target).Args; !slices.Equal(got, want) {
			t.Errorf("%s: %q", platform, got)
		}
	}
}

func TestServeOpen(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("MYRESUME_SERVER_HOST", "127.0.0.1")
	buildFile(t, "config.yaml", "builds: [{name: default, template: modern, formats: [html]}]\npublications: [{slug: /dev, resume: dev.yaml}]")
	for _, name := range []string{"occupied", "off", "failure", "quiet-watch"} {
		t.Run(name, func(t *testing.T) {
			buildFile(t, "dev.yaml", "basics: {name: Original}")
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			target := "http://" + ln.Addr().String() + "/dev"
			_, port, _ := net.SplitHostPort(ln.Addr().String())
			var diag strings.Builder
			f := &feedback{out: &diag}
			cmd := serveCommand(f)
			cmd.SetErr(&diag)
			ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
			defer cancel()
			cmd.SetContext(ctx)
			args := []string{"--port", port}
			if name != "off" {
				args = append(args, "--open")
			}
			if name == "quiet-watch" {
				f.quiet, f.level = true, slog.LevelError
				args = append(args, "--watch")
			}
			if err := cmd.ParseFlags(args); err != nil {
				t.Fatal(err)
			}
			var calls []string
			opened := make(chan struct{})
			open := func(s string) error {
				calls = append(calls, s)
				if len(calls) == 1 {
					close(opened)
				}
				return errors.New("opener failed for " + s)
			}
			if name != "occupied" {
				ln.Close()
			}
			if name == "occupied" || name == "off" {
				cancel()
				if err := runServe(cmd, f, nil, open); (err != nil) != (name == "occupied") || len(calls) != 0 {
					t.Fatalf("err=%v calls=%v", err, calls)
				}
				return
			}
			done := make(chan error, 1)
			go func() { done <- runServe(cmd, f, nil, open) }()
			select {
			case <-opened:
			case err := <-done:
				t.Fatalf("exited before open: %v", err)
			}
			want := "Original"
			if f.quiet {
				want = "Updated"
				buildFile(t, "dev.yaml", "basics: {name: Updated}")
			}
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
			for {
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				data, err := io.ReadAll(resp.Body)
				resp.Body.Close()
				if err == nil && strings.Contains(string(data), want) {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			cancel()
			if err := <-done; err != nil || !slices.Equal(calls, []string{target}) {
				t.Fatalf("err=%v calls=%v", err, calls)
			}
			if strings.Contains(diag.String(), target) || strings.Contains(diag.String(), "browser") == f.quiet {
				t.Fatal(diag.String())
			}
		})
	}
}
