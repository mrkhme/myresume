package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
)

func TestTipPaths(t *testing.T) {
	buildFixture(t)
	buildFile(t, "my cv/config.yaml", sharedSettings)
	buildFile(t, "my cv/job.yaml", "basics: {name: Example}")
	buildFile(t, "-other cv.yaml", "basics: {name: Other}")
	args := []string{"validate", "-c", "my cv/config.yaml"}
	code, out, diag := runTerminal(true, true, append(args, "--", "-other cv.yaml")...)
	if code != 0 || strings.Contains(out, "Tip:") || !strings.Contains(diag, "myresume build -c \"my cv/config.yaml\" -- \"-other cv.yaml\"") {
		t.Fatal(code, out, diag)
	}
	f := &feedback{configFile: "my cv/config.yaml"}
	want := []string{"Build your CV with myresume build -c \"my cv/config.yaml\"", "Check your environment with myresume doctor -c \"my cv/config.yaml\""}
	if got := f.validateTips(true, nil); !slices.Equal(got, want) {
		t.Fatal(got)
	}
	code, out, diag = runTerminal(true, true, append(args, "--all")...)
	_, tip, _ := strings.Cut(diag, "Tip: ")
	if code != 0 || strings.Contains(out, "Tip:") || !slices.Contains(want, strings.TrimSpace(tip)) {
		t.Fatal(code, out, diag)
	}
	f.configFile = "C:\\cv\\config.yaml"
	got := f.buildTips(true, true, "html", []string{"other.yaml"})
	if !slices.Equal(got, []string{"Explore templates with myresume template list -c \"C:\\cv\\config.yaml\"", "Export a static site with myresume site --output website -c \"C:\\cv\\config.yaml\" -- other.yaml"}) {
		t.Fatal(got)
	}
}

func TestUnsafeTipValues(t *testing.T) {
	for _, value := range []string{"$(id)", "$HOME", "%PATH%", "!var!", "a&b", "a|b", "a;b", "a\nb", "a\"b", "a'b", "a`b", "0dbeaf2e-8e22-498d-ac22-d6b0464c5c37"} {
		f := &feedback{}
		tips := []string{
			f.validateTips(false, []string{value})[0],
			f.buildTips(false, false, "html", []string{value})[1],
			f.buildListTips([]config.Build{{Name: value}})[1],
			f.templateListTips([]render.Info{{Name: value, Type: "html"}})[0],
		}
		f.configFile = value
		tips = append(tips, f.validateTips(true, nil)...)
		tips = append(tips, f.buildListTips(nil)...)
		for _, tip := range tips {
			if tip != generalTip {
				t.Errorf("%q: %s", value, tip)
			}
		}
	}
}
