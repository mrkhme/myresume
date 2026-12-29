package cli

import (
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
)

func TestListTipCandidates(t *testing.T) {
	f := &feedback{}
	if got := f.buildListTips(nil); !slices.Equal(got, []string{
		"Run myresume build add --help",
		"Explore templates with myresume template list",
	}) {
		t.Fatal(got)
	}
	builds := []config.Build{{Name: "web"}, {Name: "paper"}}
	if got := f.buildListTips(builds); !slices.Equal(got, []string{
		"Run all builds with myresume build",
		"Run myresume build --name web",
		"Run myresume build --name paper",
	}) {
		t.Fatal(got)
	}
	list := []render.Info{{Name: "modern", Type: "html"}, {Name: "modern-md", Type: "md"}, {Name: "brief", Type: "docx"}}
	if got := f.templateListTips(list); !slices.Equal(got, []string{
		"Try myresume build --template modern --format html",
		"Try myresume build --template modern-md --format md",
		"Try myresume build --template brief --format docx",
	}) {
		t.Fatal(got)
	}
}

func TestListTipChannels(t *testing.T) {
	buildFixture(t)
	buildFile(t, "cv/config.yaml", "builds: [{name: text, template: modern-md, formats: [md]}]")
	code, out, diag := runTerminal(true, true, "build", "add", "website", "--template", "modern", "--format", "html", "-c", "cv/config.yaml")
	if code != 0 || !strings.Contains(out, "Added build: website") || strings.Count(diag, "Tip:") != 1 ||
		!strings.Contains(diag, "Tip: Run myresume build --name website -c cv/config.yaml") {
		t.Fatal(code, out, diag)
	}
	for _, name := range []string{"build", "template"} {
		args := []string{name, "list", "-c", "cv/config.yaml"}
		code, table, diag := invoke(args...)
		if code != 0 || diag != "" {
			t.Fatal(code, table, diag)
		}
		code, out, diag := runTerminal(true, true, args...)
		if code != 0 || out != "\n"+table+"\n" || strings.Count(diag, "Tip:") != 1 || !strings.Contains(diag, " -c cv/config.yaml") {
			t.Fatal(code, out, diag)
		}
		if code, out, diag := runTerminal(true, true, append(args, "-q")...); code != 0 || out != table || diag != "" {
			t.Fatal(code, out, diag)
		}
		var errors strings.Builder
		r, w := io.Pipe()
		r.Close()
		code = run(args, w, &errors, BuildInfo{}, func(io.Writer) (bool, bool) { return true, false })
		w.Close()
		if code == 0 || strings.Contains(errors.String(), "Tip:") {
			t.Fatal(code, errors.String())
		}
	}
}
