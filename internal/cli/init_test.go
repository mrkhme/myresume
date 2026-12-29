package cli

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/workspace"
)

func TestInitArguments(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	for _, args := range [][]string{{"init", ""}, {"init", " "}, {"init", "first", "second"}} {
		code, out, diag := invoke(args...)
		if code == 0 || out != "" || !strings.Contains(diag, "myresume init [directory]") {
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
	code, out, diag := invoke("init", "my cv/demo")
	if code != 0 || out != "Workspace ready: my cv/demo\n" || strings.Contains(diag, "resume-modern.pdf") {
		t.Fatal(code, out, diag)
	}
	for _, want := range []string{"Your first CV is ready!", "Created", "resume-modern.html", "my cv/demo", "Edit", "resume.yaml", "myresume build", "myresume serve --watch"} {
		if !strings.Contains(diag, want) {
			t.Errorf("missing %q in %q", want, diag)
		}
	}
	for _, value := range []string{"John Doe", "Example Studio", "Example University"} {
		checkPage(t, "my cv/demo/resume-modern.html", value)
	}
	checkPage(t, "my cv/demo/config.yaml", "formats: [html]")
	checkPage(t, "my cv/demo/config.yaml", "# - name: word")
	for _, p := range []string{"outside", "my cv/demo/resume-modern-docx.docx", "my cv/demo/resume-modern.pdf", "my cv/demo/dist", "my cv/demo/index.html", "my cv/demo/master-resume.yaml"} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s: %v", p, err)
		}
	}
}

func TestInitKeptPreview(t *testing.T) {
	buildFixture(t)
	if err := os.Mkdir("demo", 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"resume-modern.html", "resume-modern.pdf"} {
		if err := os.WriteFile("demo/"+name, []byte("private"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	code, out, diag := invoke("init", "demo")
	if code != 0 || out != "Workspace ready: demo\n" || strings.Contains(diag, "first CV") || strings.Contains(diag, "private") ||
		!strings.Contains(strings.Join(strings.Fields(diag), " "), "Created config.yaml, resume.yaml Kept resume-modern.html, resume-modern.pdf") {
		t.Fatal(code, out, diag)
	}
	if code, out, diag := invoke("init", "-q", "demo"); code != 0 || out != "Workspace ready: demo\n" || diag != "" {
		t.Fatal(code, out, diag)
	}
}

func TestInitPDFReport(t *testing.T) {
	var diag strings.Builder
	f := feedback{out: &diag}
	f.showInit("demo", "resume.yaml", workspace.Result{"resume-modern.html": false, "resume-modern.pdf": true})
	report := strings.Join(strings.Fields(diag.String()), " ")
	if !strings.Contains(report, "Your first CV is ready! Created resume-modern.pdf Kept resume-modern.html") {
		t.Fatal(report)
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
	t.Run("shared failed download", func(t *testing.T) {
		buildFixture(t)
		if code, _, diag := invoke("init", "--setup"); code == 0 || (!strings.Contains(diag, "offline test") && !strings.Contains(diag, "renderer unavailable")) {
			t.Fatal(code, diag)
		}
		if _, err := os.Stat("resume.yaml"); !errors.Is(err, os.ErrNotExist) {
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
			checkPage(t, dir+"/resume-modern.html", "John Doe")
			checkPage(t, dir+"/config.yaml", "formats: [html, pdf]")
			checkPage(t, dir+"/resume-modern.pdf", "%PDF-")
		}
	})
}
