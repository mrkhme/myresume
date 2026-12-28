package cli

import (
	"os"
	"strings"
	"testing"
)

func TestNamedBuilds(t *testing.T) {
	buildFixture(t)
	buildFile(t, "cv.nl.yaml", "basics: {name: Private}")
	buildFile(t, "config.yaml", `builds:
 - {name: web, template: modern, formats: [html], filename: public}
 - {name: text, template: modern-md, formats: [md]}
`)
	for _, args := range [][]string{{"--name", ""}, {"--name", "unknown"}, {"--name", "web", "--format", "html"}, {"--name", "web", "--template", "modern"}} {
		if code, out, diag := invoke(append([]string{"build", "cv.nl.yaml"}, args...)...); code != 1 || out != "" || diag == "" {
			t.Fatal(args, code, out, diag)
		}
	}
	code, out, diag := invoke("build", "cv.nl.yaml")
	if code != 0 || strings.Index(out, "public.html") < 0 || strings.Index(out, "cv.nl-modern-md.md") < strings.Index(out, "public.html") || !strings.Contains(diag, "text") || strings.Contains(diag, "Private") {
		t.Fatal(code, out, diag)
	}
	checkPage(t, "cv.nl-modern-md.md", "# Private")
	checkPage(t, "public.html", "Private")
	buildFile(t, "config.yaml", `builds:
 - {name: paper, template: modern, formats: [pdf]}
 - {name: text, template: modern-md, formats: [md]}
`)
	if code, out, diag := invoke("build", "cv.nl.yaml", "--name", "text", "-q"); code != 0 || out+diag != "" {
		t.Fatal(code, out, diag)
	}
}

func TestBuildAllOrNothing(t *testing.T) {
	buildFixture(t)
	buildFile(t, "resume.yaml", "basics: {name: Private}")
	buildFile(t, "templates/broken/index.html", "{{")
	buildFile(t, "resume-modern.html", "old")
	for _, tc := range []struct{ second, want string }{
		{"modern, formats: [html]", "resume-modern.html"},
		{"broken, formats: [html]", "broken"},
		{"modern, formats: [pdf]", "myresume setup"},
		{"modern, formats: [md]", "does not support"},
	} {
		buildFile(t, "config.yaml", "builds:\n - {name: first, template: modern, formats: [html]}\n - {name: second, template: "+tc.second+"}")
		for _, cmd := range []string{"build", "doctor"} {
			code, out, diag := invoke(cmd)
			if code != 1 || !strings.Contains(diag, "second") || !strings.Contains(diag, tc.want) || strings.Contains(out+diag, "Private") || cmd == "build" && out != "" {
				t.Fatal(cmd, code, out, diag)
			}
			if tc.want == "resume-modern.html" && !strings.Contains(diag, "first") {
				t.Fatal(diag)
			}
			checkPage(t, "resume-modern.html", "old")
		}
	}
	if _, err := os.Stat("resume-modern.pdf"); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
