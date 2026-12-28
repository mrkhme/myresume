package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/chromium"
)

func TestDoctorFormats(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Private}")
	for _, tc := range []struct {
		configured      string
		available       bool
		formats, status string
		fails           bool
	}{
		{"", false, "html", "Warning", false},
		{"", true, "html, pdf", chromium.Version, false},
		{"html", true, "html", chromium.Version, false},
		{"pdf", false, "pdf", "myresume setup", true},
		{"pdf", true, "pdf", chromium.Version, false},
	} {
		if tc.configured != "" {
			buildFile(t, "config.yaml", "builds: [{name: test, template: modern, formats: ["+tc.configured+"]}]")
		}
		var out strings.Builder
		err := runDoctor(&out, "", "dev", tc.available)
		if (err != nil) != tc.fails || !strings.Contains(out.String(), " "+tc.formats+"\n") || !strings.Contains(out.String(), tc.status) {
			t.Errorf("%+v: %s %v", tc, out.String(), err)
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 2 {
		t.Fatal(files, err)
	}
}

func TestDoctorWorkspace(t *testing.T) {
	buildFixture(t)
	buildFile(t, "demo/config.yaml", "templates: {default: modern-md}\nbuilds: [{name: text, template: modern-md, formats: [md]}]")
	buildFile(t, "demo/resume.yaml", "basics: {name: Private}")
	buildFile(t, "demo/resume-modern-md.md", "previous")
	code, out, diag := invoke("doctor", "-q", "-c", "demo/config.yaml")
	for _, want := range []string{"dev", filepath.Join("demo", "config.yaml"), "Valid", "resume.yaml", "modern-md", " md\n", "Chromium", "myresume setup"} {
		if code != 0 || !strings.Contains(out, want) || strings.Contains(out, "Private") || diag != "" {
			t.Fatalf("want %q: %d %q %q", want, code, out, diag)
		}
	}
	checkPage(t, "demo/resume-modern-md.md", "previous")
	if files, err := os.ReadDir("demo"); err != nil || len(files) != 3 {
		t.Fatal(files, err)
	}
	buildFile(t, "demo/config.yaml", "builds: [{name: test, template: modern, formats: [md]}]")
	if code, out, diag := invoke("doctor", "-c", "demo/config.yaml"); code != 1 || !strings.Contains(diag, "does not support md") {
		t.Fatal(code, out, diag)
	}
}

func TestDoctorProblems(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Private}")
	buildFile(t, "invalid.yaml", "basics: {email: Private}")
	buildFile(t, "broken.yaml", "resume: [Private")
	buildFile(t, "templates/own/index.html", "{{image .basics.name}}")
	buildFile(t, "templates/print/index.html", "OK")
	buildFile(t, "templates/print/print.html", "{{")
	for _, tc := range []struct {
		file, source, template, formats string
		skipped                         int
		want                            string
	}{
		{"missing.yaml", "", "", "", 3, "missing.yaml"},
		{"broken.yaml", "", "", "", 3, "broken.yaml"},
		{"", "invalid.yaml", "", "", 1, "basics.email"},
		{"", "missing.yaml", "", "", 1, "missing.yaml"},
		{"", "", "own", "", 0, "rendering failed"},
		{"", "", "print", "pdf", 0, "print.html"},
		{"", "", "", "pdf", 0, "myresume setup"},
	} {
		t.Setenv("MYRESUME_RESUME_DEFAULT", tc.source)
		t.Setenv("MYRESUME_TEMPLATES_DEFAULT", tc.template)
		if tc.formats != "" {
			name := tc.template
			if name == "" {
				name = "modern"
			}
			buildFile(t, "config.yaml", "builds: [{name: test, template: "+name+", formats: ["+tc.formats+"]}]")
		}
		code, out, diag := invoke("doctor", "--quiet", "-c", tc.file)
		if code != 1 || !strings.Contains(out, "Failed") || !strings.Contains(out, "Chromium") || strings.Count(out, "Skipped") != tc.skipped ||
			!strings.Contains(diag, tc.want) || strings.Contains(out+diag, "Private") {
			t.Errorf("%+v: %d %q %q", tc, code, out, diag)
		}
	}
	if code, out, _ := invoke("doctor", "resume.yaml"); code != 1 || out != "" {
		t.Fatal(code, out)
	}
}
