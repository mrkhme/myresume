package main

import (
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
}
