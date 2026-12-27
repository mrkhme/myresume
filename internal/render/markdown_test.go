package render

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdown(t *testing.T) {
	html, err := markdown("**Go** *yes* [safe](https://example.org) [bad](javascript:alert) [local](file:///a) ![photo](https://example.org/img) <http://unsafe> <https://ok> <script>alert(1)</script>")
	if err != nil {
		t.Fatal(err)
	}
	s := string(html)
	for _, want := range []string{"<strong>Go</strong>", "<em>yes</em>", `href="https://example.org"`, `href="https://ok"`} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s in %s", want, s)
		}
	}
	for _, bad := range []string{"<script", "<img", "javascript:", "file:", `href="http:`} {
		if strings.Contains(s, bad) {
			t.Errorf("unexpected %s in %s", bad, s)
		}
	}
}

func TestMarkdownTemplates(t *testing.T) {
	dir := t.TempDir()
	doc := map[string]any{"basics": map[string]any{"summary": "**Go**"}}
	for _, name := range []string{"index.html", "print.html"} {
		put(t, filepath.Join(dir, "brief", name), `{{markdown .basics.summary}} {{.basics.summary}}`)
	}
	for _, src := range []string{"cv.yaml", "cv.json"} {
		s, err := Prepare("brief", dir, src, doc)
		if err != nil {
			t.Fatal(err)
		}
		for _, content := range [][]byte{s.HTML, s.Print} {
			if !strings.Contains(string(content), "<strong>Go</strong>") || !strings.Contains(string(content), "**Go**") {
				t.Fatal(string(content))
			}
		}
		s, err = Prepare("modern", dir, src, doc)
		if err != nil || !strings.Contains(string(s.HTML), "**Go**") || strings.Contains(string(s.HTML), "<strong>Go</strong>") {
			t.Fatal(src, err)
		}
	}
}
