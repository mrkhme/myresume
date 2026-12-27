package cli

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/chromium"
)

func TestInitArguments(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	for _, args := range [][]string{{"init"}, {"init", ""}, {"init", " "}, {"init", "first", "second"}} {
		code, out, diag := invoke(args...)
		if code == 0 || out != "" || !strings.Contains(diag, "myresume init <directory>") {
			t.Errorf("%q: %d %q %q", args, code, out, diag)
		}
	}
	for _, flag := range []string{"--empty", "--example"} {
		if code, _, diag := invoke("init", "demo", flag); code == 0 || !strings.Contains(diag, flag) {
			t.Fatal(flag, diag)
		}
	}
	code, out, diag := invoke("init", "--help")
	if code != 0 || diag != "" || !strings.Contains(out, "--setup") || !strings.Contains(out, "myresume init .") {
		t.Errorf("%d %q %q", code, out, diag)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("unexpected writes: %v %v", entries, err)
	}
}

func TestInitFixedPreview(t *testing.T) {
	buildFixture(t)
	t.Setenv("MYRESUME_OUTPUT_DIRECTORY", "outside")
	t.Setenv("MYRESUME_OUTPUT_FORMATS", "pdf")
	t.Setenv("MYRESUME_RESUME_DEFAULT", "missing.yaml")
	t.Setenv("MYRESUME_TEMPLATES_DEFAULT", "missing")
	if code, _, diag := invoke("init", "my cv/demo"); code != 0 {
		t.Fatal(diag)
	}
	for _, value := range []string{"John Doe", "Example Studio", "Example University"} {
		checkPage(t, "my cv/demo/resume.html", value)
	}
	for _, p := range []string{"outside", "my cv/demo/resume.pdf", "my cv/demo/dist", "my cv/demo/index.html", "my cv/demo/master-resume.yaml"} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s: %v", p, err)
		}
	}
}

type offlineTransport struct{}

func (offlineTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("offline test")
}

func TestInitSetup(t *testing.T) {
	old := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: offlineTransport{}}
	t.Cleanup(func() { http.DefaultClient = old })
	t.Run("failed download", func(t *testing.T) {
		buildFixture(t)
		if code, _, diag := invoke("init", "demo", "--setup"); code == 0 || (!strings.Contains(diag, "offline test") && !strings.Contains(diag, "renderer unavailable")) {
			t.Fatal(code, diag)
		}
		if _, err := os.Stat("demo"); !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
	})
	t.Run("reuse", func(t *testing.T) {
		if os.Getenv("MYRESUME_TEST_PDF") != "1" {
			t.Skip("requires myresume setup")
		}
		if !chromium.Available() {
			t.Fatal("requires myresume setup")
		}
		t.Chdir(t.TempDir())
		for _, args := range [][]string{{"setup"}, {"init", "demo", "--setup"}, {"init", "demo", "--setup"}, {"init", "auto"}} {
			if code, _, diag := invoke(args...); code != 0 {
				t.Fatal(args, diag)
			}
		}
		for _, dir := range []string{"demo", "auto"} {
			checkPage(t, dir+"/resume.html", "John Doe")
			checkPage(t, dir+"/resume.pdf", "%PDF-")
		}
	})
}
