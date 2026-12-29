package cli

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mrkhme/myresume/internal/config"
)

func TestSharedInit(t *testing.T) {
	buildFixture(t)
	file, err := config.GlobalFile()
	if err != nil {
		t.Fatal(err)
	}
	if code, _, diag := invoke("init"); code != 0 || !strings.Contains(diag, file) {
		t.Fatal(code, diag)
	}
	checkPage(t, "resume-modern.html", "John Doe")
	entries, err := os.ReadDir(".")
	if err != nil || len(entries) != 2 {
		t.Fatal(entries, err)
	}
	entries, err = os.ReadDir(filepath.Join(filepath.Dir(file), "templates"))
	if err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
	buildFile(t, file, "resume: {default: sub/job.json}\noutput: {directory: out}\nbuilds: [{name: text, template: modern-md, formats: [md]}]")
	t.Chdir(t.TempDir())
	if code, _, diag := invoke("init"); code != 0 || !strings.Contains(diag, filepath.Join("sub", "job.json")) {
		t.Fatal(code, diag)
	}
	checkPage(t, "out/job-modern.html", "John Doe")
	checkPage(t, file, "modern-md")
	if code, _, diag := invoke("init", "."); code != 0 {
		t.Fatal(diag)
	}
	checkPage(t, "resume-modern.html", "John Doe")
	for _, args := range [][]string{{"init"}, {"init", "--setup"}} {
		if code, out, diag := invoke(args...); code == 0 || out != "" || !strings.Contains(diag, "myresume init .") {
			t.Fatal(code, out, diag)
		}
	}
}

const sharedSettings = "resume: {default: job.yaml}\noutput: {directory: out}\nbuilds: [{name: main, template: modern, formats: [html]}]\n"

func TestSharedCommands(t *testing.T) {
	buildFixture(t)
	file, err := config.GlobalFile()
	if err != nil {
		t.Fatal(err)
	}
	settings := sharedSettings + "publications: [{slug: /dev, resume: dev.yaml}]"
	buildFile(t, file, settings)
	for _, name := range []string{"job.yaml", "dev.yaml", "resumes/other.yaml"} {
		buildFile(t, name, "basics: {name: Shared}")
	}
	for _, args := range [][]string{{"build"}, {"validate"}, {"validate", "--all"}, {"doctor"}} {
		code, out, diag := invoke(args...)
		if code != 0 || !strings.Contains(out+diag, "job.yaml") {
			t.Fatal(args, code, out, diag)
		}
		if args[0] == "doctor" && !strings.Contains(out, file) {
			t.Fatal(out)
		}
		if len(args) > 1 && (!strings.Contains(out, "dev.yaml") || !strings.Contains(out, "other.yaml")) {
			t.Fatal(out)
		}
	}
	checkPage(t, "out/job-modern.html", "Shared")
	for _, args := range [][]string{{"build", "list"}, {"build", "add", "extra", "--template", "modern", "--format", "html", "--filename", "extra"}} {
		if code, _, diag := invoke(args...); code == 0 {
			t.Fatal(args, diag)
		}
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != settings {
		t.Fatal("global build settings changed")
	}
	buildFile(t, file, "invalid")
	if code, out, _ := invoke("doctor"); code == 0 || !strings.Contains(out, file) {
		t.Fatal(code, out)
	}
}

func TestSharedTemplateExport(t *testing.T) {
	buildFixture(t)
	file, err := config.GlobalFile()
	if err != nil {
		t.Fatal(err)
	}
	local, err := filepath.Abs("config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{file, local, filepath.Join(t.TempDir(), "custom.yaml")} {
		buildFile(t, path, sharedSettings+"templates: {directory: themes}")
		args := []string{"template", "init", "ontwerp", "--from", "modern"}
		if path != file && path != local {
			args = append(args, "-c", path)
		}
		dest := filepath.Join(filepath.Dir(path), "themes", "ontwerp")
		if code, out, diag := invoke(args...); code != 0 || !strings.Contains(out, dest) {
			t.Fatal(code, out, diag)
		}
		index := filepath.Join(dest, "index.html")
		buildFile(t, index, "keep")
		if code, out, _ := invoke(args...); code == 0 || out != "" {
			t.Fatal(code, out)
		}
		checkPage(t, index, "keep")
	}
}

func TestSharedWatch(t *testing.T) {
	buildFixture(t)
	t.Setenv("MYRESUME_SERVER_HOST", "127.0.0.1")
	file, err := config.GlobalFile()
	if err != nil {
		t.Fatal(err)
	}
	buildFile(t, file, sharedSettings)
	buildFile(t, "job.yaml", "basics: {name: First}")
	buildFile(t, "dev.yaml", "basics: {name: Second}")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := ln.Addr().String()
	_, port, _ := net.SplitHostPort(address)
	ln.Close()
	ctx, cancel := context.WithCancel(t.Context())
	cmd := serveCommand(&feedback{out: io.Discard})
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--watch", "--port", port})
	done := make(chan error, 1)
	go func() { done <- cmd.ExecuteContext(ctx) }()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	client := http.Client{Timeout: time.Second}
	expect := func(path string, status int, want string) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			resp, err := client.Get("http://" + address + path)
			if err != nil {
				continue
			}
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err == nil && resp.StatusCode == status && strings.Contains(string(body), want) {
				return
			}
		}
		t.Fatal(path, status, want)
	}
	expect("/", 200, "First")
	buildFile(t, file, sharedSettings+"publications: [{slug: /dev, resume: dev.yaml}]")
	expect("/dev", 200, "Second")
	expect("/", 404, "")
	buildFile(t, file, sharedSettings+"publications: []")
	expect("/dev", 404, "")
	expect("/", 404, "")
}
