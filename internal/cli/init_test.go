package cli

import (
	"os"
	"strings"
	"testing"
)

func TestInitArguments(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	for _, args := range [][]string{{"init"}, {"init", ""}, {"init", " "}, {"init", "first", "second"}, {"init", "--example"}} {
		code, out, diag := invoke(args...)
		if code == 0 || out != "" || !strings.Contains(diag, "myresume init <directory>") {
			t.Errorf("%q: %d %q %q", args, code, out, diag)
		}
	}
	code, out, diag := invoke("init", "--help")
	if code != 0 || diag != "" || !strings.Contains(out, "--example") || !strings.Contains(out, "myresume init .") {
		t.Errorf("%d %q %q", code, out, diag)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("unexpected writes: %v %v", entries, err)
	}
}
