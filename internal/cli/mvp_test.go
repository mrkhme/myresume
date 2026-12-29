package cli

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/server"
)

// TestMVP exercises the installed browser, without downloading it during tests.
func TestMVP(t *testing.T) {
	if os.Getenv("MYRESUME_TEST_PDF") != "1" {
		t.Skip("requires myresume setup")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	for _, key := range []string{"RESUME_DEFAULT", "OUTPUT_DIRECTORY", "OUTPUT_FORMATS", "TEMPLATES_DEFAULT", "TEMPLATES_DIRECTORY", "SERVER_CACHE", "SERVER_DOWNLOAD"} {
		t.Setenv("MYRESUME_"+key, "")
	}
	buildFile(t, "config.yaml", "builds: [{name: default, template: modern, formats: [html, pdf]}]\npublications:\n  - {slug: /dev, resume: dev.yaml}\n  - {slug: /public, resume: public.yaml, template: local}\n")
	buildFile(t, "resume.yaml", "basics: {name: Private}")
	buildFile(t, "templates/local/index.html", "<h1>{{.basics.name}}</h1>")
	buildFile(t, "templates/local/print.html", "<title>Paper {{.basics.name}}</title><p>{{.basics.name}}</p>")
	for _, name := range []string{"dev", "public"} {
		buildFile(t, name+".yaml", "basics: {name: Example-"+name+"}")
		stem := name + "-modern"
		args := []string{"build", name + ".yaml"}
		if name == "public" {
			stem = name + "-local"
			args = append(args, "--template", "local")
		}
		if code, _, diag := invoke(args...); code != 0 {
			t.Fatal(diag)
		}
		checkPage(t, stem+".html", "Example-"+name)
		checkPage(t, stem+".pdf", "%PDF-")
	}
	w, err := config.Load(dir, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := server.New(w, chromium.PDF, chromium.Available(), log.Default(), false)
	if err != nil {
		t.Fatal(err)
	}
	site := httptest.NewServer(handler)
	defer site.Close()
	get := func(path string, status int) []byte {
		t.Helper()
		r, err := site.Client().Get(site.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		data, err := io.ReadAll(r.Body)
		if err != nil || r.StatusCode != status {
			t.Fatalf("%s: %d %v", path, r.StatusCode, err)
		}
		return data
	}
	buildFile(t, "resume.yaml", "basics: {name: PrivateChanged}")
	for _, path := range []string{"/", "/download", "/resume.yaml", "/config.yaml", "/dev.yaml", "/resume.html"} {
		get(path, http.StatusNotFound)
	}
	for _, name := range []string{"dev", "public"} {
		path := "/" + name
		page := string(get(path, 200))
		if !strings.Contains(page, "Example-"+name) || strings.Contains(page, "Private") {
			t.Fatal("unexpected publication", path)
		}
		buildFile(t, name+".yaml", "basics: {name: Updated}")
		if string(get(path, 200)) != page {
			t.Fatal("unexpected reload")
		}
		pdf := get(path+"/download", 200)
		if !bytes.HasPrefix(pdf, []byte("%PDF-")) || !bytes.Equal(pdf, get(path+"/download", 200)) {
			t.Fatal("invalid or uncached PDF")
		}
		if name == "public" && !bytes.Contains(pdf, []byte("Paper Example-public")) {
			t.Fatal("expected print.html title from the original snapshot")
		}
	}
}

func TestMarkdownPDF(t *testing.T) {
	if os.Getenv("MYRESUME_TEST_PDF") != "1" {
		t.Skip("requires myresume setup")
	}
	t.Chdir(t.TempDir())
	for _, key := range []string{"OUTPUT_DIRECTORY", "TEMPLATES_DIRECTORY"} {
		t.Setenv("MYRESUME_"+key, "")
	}
	buildFile(t, "cv.yaml", "basics: {name: Example, summary: '**Go**'}")
	for _, formats := range []string{"md,html,pdf", "pdf"} {
		if formats == "pdf" {
			buildFile(t, "cv-modern-md.md", "previous Markdown")
			buildFile(t, "cv-modern-md.html", "previous HTML")
			buildFile(t, "cv-modern-md.pdf", "previous PDF")
		}
		if code, _, diag := invoke("build", "cv.yaml", "--template", "modern-md", "--format", formats); code != 0 {
			t.Fatal(diag)
		}
		checkPage(t, "cv-modern-md.pdf", "%PDF-")
		if formats == "pdf" {
			checkPage(t, "cv-modern-md.md", "previous Markdown")
			checkPage(t, "cv-modern-md.html", "previous HTML")
		} else {
			checkPage(t, "cv-modern-md.md", "**Go**")
			checkPage(t, "cv-modern-md.html", "<strong>Go</strong>")
		}
	}
}
