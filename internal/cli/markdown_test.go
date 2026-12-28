package cli

import (
	"net"
	"os"
	"strings"
	"testing"
)

// Avoid starting a server even if a regression allows the publication.
func occupiedPort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return port
}

func TestRejectMarkdownCV(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Example}")
	buildFile(t, "resumes/cv.md", "**private**")
	buildFile(t, "cv-modern.html", "previous")
	buildFile(t, "config.yaml", "builds: [{name: default, template: modern, formats: [html]}]\nserver: {host: 127.0.0.1}\npublications: [{path: /dev, resume: resumes/cv.md}]")
	for _, args := range [][]string{
		{"validate", "resumes/cv.md"},
		{"validate", "--all"},
		{"build", "resumes/cv.md", "--format", "html"},
		{"site", "resumes/cv.md", "--output", "web"},
		{"serve", "--port", occupiedPort(t)},
	} {
		if code, out, diag := invoke(args...); code == 0 || out != "" || !strings.Contains(diag, "cv.md") || strings.Contains(diag, "private") {
			t.Errorf("%v: %d %q %q", args, code, out, diag)
		}
	}
	buildFile(t, "config.yaml", "builds: [{name: default, template: modern, formats: [html]}]\nresume: {default: resumes/cv.md}")
	if code, _, diag := invoke("validate", "--all"); code == 0 || !strings.Contains(diag, "cv.md") {
		t.Fatal(code, diag)
	}
	checkPage(t, "cv-modern.html", "previous")
	if _, err := os.Stat("web"); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestRejectLegacyMarkdownTemplate(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {summary: '**Go**'}")
	buildFile(t, "resume-own.html", "previous")
	buildFile(t, "templates/own/index.html", `{{if markdownSource}}{{markdown .basics.summary}}{{end}}`)
	if code, _, diag := invoke("build", "--template", "own", "--format", "html"); code == 0 || !strings.Contains(diag, "template") {
		t.Fatal(code, diag)
	}
	checkPage(t, "resume-own.html", "previous")
}
