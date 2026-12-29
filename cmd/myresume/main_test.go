package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestExecutable(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "myresume")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if output, err := exec.Command("go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if runtime.GOOS == "linux" {
		t.Run("CLI without desktop", func(t *testing.T) {
			t.Setenv("DISPLAY", "")
			t.Setenv("WAYLAND_DISPLAY", "")
			t.Setenv("GDK_BACKEND", "x11")
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "resume.yaml"), []byte("{}"), 0600); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"version"}, {"--help"}, {"validate"}, {"build", "--format", "html"}, {"edit"}} {
				cmd := exec.Command(exe, args...)
				cmd.Dir = dir
				out, err := cmd.CombinedOutput()
				if args[0] == "edit" {
					if err == nil || !strings.Contains(string(out), "edit requires") {
						t.Fatalf("expected a desktop error, got %v: %s", err, out)
					}
				} else if err != nil {
					t.Fatalf("%v: %v: %s", args, err, out)
				}
			}
		})
	}
	t.Run("offline validation", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Error("attempted to load external schema")
		}))
		defer server.Close()
		dir := t.TempDir()
		path := filepath.Join(dir, "resume.yaml")
		for _, valid := range []bool{true, false} {
			source := "$schema: " + server.URL + "\nbasics: {}\n"
			if !valid {
				source += "skills: [{level: 23}]\n"
			}
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(exe, "validate")
			cmd.Dir = dir
			cmd.Env = append(cmd.Environ(), "MYRESUME_RESUME_DEFAULT=")
			output, err := cmd.CombinedOutput()
			if (err == nil) != valid || !valid && !strings.Contains(string(output), "skills[0].level") {
				t.Fatalf("%v: %s", err, output)
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != source {
				t.Fatal("CV changed", err)
			}
			if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
				t.Fatal(entries, err)
			}
		}
	})
	dir := t.TempDir()
	for _, tc := range []struct {
		arg  string
		code int
		want string
	}{
		{"--help", 0, "myresume"},
		{"version", 0, "myresume dev"},
		{"bad-command", 1, "bad-command"},
	} {
		t.Run(tc.arg, func(t *testing.T) {
			cmd := exec.Command(exe, tc.arg)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "HOME="+dir, "USERPROFILE="+dir)
			var out, diag strings.Builder
			cmd.Stdout, cmd.Stderr = &out, &diag
			err := cmd.Run()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.code {
				t.Fatalf("expected exit %d, got %v (%v): %s", tc.code, cmd.ProcessState, err, diag.String())
			}
			got, other := out.String(), diag.String()
			if tc.code != 0 {
				got, other = other, got
			}
			if !strings.Contains(got, tc.want) || other != "" {
				t.Errorf("stdout %q, stderr %q", out.String(), diag.String())
			}
			if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
				t.Errorf("expected empty workspace: %v, %v", entries, err)
			}
		})
	}

	for _, target := range []string{"", ".", "my cv"} {
		t.Run("init "+target, func(t *testing.T) {
			cwd, home := t.TempDir(), t.TempDir()
			cmd := exec.Command(exe, "init")
			if target != "" {
				cmd.Args = append(cmd.Args, target)
			}
			cmd.Dir = cwd
			cmd.Env = append(os.Environ(), "HOME="+home, "USERPROFILE="+home)
			var diag strings.Builder
			cmd.Stderr = &diag
			out, err := cmd.Output()
			if err != nil || string(out) != "Workspace ready: "+filepath.Clean(target)+"\n" ||
				!strings.Contains(diag.String(), "Your first CV is ready!") || strings.Contains(diag.String(), "Tip:") {
				t.Fatalf("init: %v %s %s", err, out, diag.String())
			}
			data, err := os.ReadFile(filepath.Join(cwd, target, "resume.yaml"))
			if err != nil || !strings.Contains(string(data), "John Doe") {
				t.Fatalf("CV: %s %v", data, err)
			}
			if target == "" {
				if _, err := os.Stat(filepath.Join(home, ".myresume", "config.yaml")); err != nil {
					t.Fatal(err)
				}
				return
			}
			if files, err := os.ReadDir(home); err != nil || len(files) != 0 {
				t.Fatalf("home: %v %v", files, err)
			}
		})
	}

	t.Run("invalid workspace config", func(t *testing.T) {
		cwd := t.TempDir()
		path := filepath.Join(cwd, "config.yaml")
		const invalid = "broken: ["
		if err := os.WriteFile(path, []byte(invalid), 0600); err != nil {
			t.Fatal(err)
		}
		for _, arg := range []string{"--help", "version"} {
			cmd := exec.Command(exe, arg)
			cmd.Dir = cwd
			if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "myresume") {
				t.Fatalf("%s: %v %s", arg, err, out)
			}
		}
		data, err := os.ReadFile(path)
		if err != nil || string(data) != invalid {
			t.Fatal("config modified")
		}
	})
}
