package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/config"
)

func TestAutomaticTextBuild(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Alex}")
	code, out, diag := runTerminal(true, true, "build", "--template", "unicode", "-v")
	if code != 0 || !strings.Contains(diag, "txt (automatic)") || strings.Contains(diag, "Chromium") ||
		strings.Contains(diag, "setup") || strings.Contains(diag, "index.txt") {
		t.Fatal(code, out, diag)
	}
	checkPage(t, "resume-unicode.txt", "Alex")
	if files, err := os.ReadDir("."); err != nil || len(files) != 2 {
		t.Fatal(files, err)
	}
	w := config.Defaults(".")
	w.Templates.Default = "unicode"
	results, err := planBuilds(w, nil, true)
	if err != nil || len(results[0].files) != 1 || results[0].files[0].path != "resume-unicode.txt" {
		t.Fatal(results, err)
	}
	buildFile(t, "templates/unicode/index.html", "local")
	if code, _, diag := invoke("build", "--template", "unicode"); code != 0 {
		t.Fatal(diag)
	}
	checkPage(t, "resume-unicode.html", "local")
	if code, _, diag := invoke("build", "--template", "unicode", "--format", "txt"); code == 0 || !strings.Contains(diag, "txt") {
		t.Fatal(diag)
	}
	checkPage(t, "resume-unicode.txt", "Alex")
}

func TestNamedTextBuild(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Alex}")
	buildFile(t, "config.yaml", "builds: [{name: base, template: unicode, formats: [txt]}]")
	if code, _, diag := invoke("build", "add", "retro", "--template", "ascii", "--format", "txt,md,html", "--filename", "cv"); code != 0 {
		t.Fatal(diag)
	}
	if code, out, diag := invoke("build", "list"); code != 0 || !strings.Contains(strings.Join(strings.Fields(out), " "), "retro ascii txt,md,html cv") {
		t.Fatal(out, diag)
	}
	if code, out, diag := invoke("doctor"); code != 0 || !strings.Contains(out, "cv.txt") || strings.Contains(out, "setup") {
		t.Fatal(out, diag)
	}
	if code, _, diag := invoke("build", "--name", "retro"); code != 0 {
		t.Fatal(diag)
	}
	for _, file := range []string{"cv.txt", "cv.md", "cv.html"} {
		checkPage(t, file, "Alex")
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 5 {
		t.Fatal(files, err)
	}
}

func TestIncompatibleTextBuildsPreserveFiles(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Alex}")
	buildFile(t, "resume-unicode.txt", "previous")
	for _, invalid := range []string{
		"template: modern, formats: [txt]",
		"template: modern-md, formats: [txt]",
		"template: modern-docx, formats: [txt]",
		"template: ascii, formats: [docx]",
	} {
		buildFile(t, "config.yaml", "builds: [{name: base, template: unicode, formats: [txt]}, {name: invalid, "+invalid+"}]")
		for _, cmd := range []string{"build", "doctor"} {
			if code, _, diag := invoke(cmd); code == 0 || !strings.Contains(diag, "invalid") {
				t.Fatal(cmd, diag)
			}
		}
		checkPage(t, "resume-unicode.txt", "previous")
	}
}
