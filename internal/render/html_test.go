package render

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func isolate(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	return filepath.Join(home, ".myresume", "templates")
}

func put(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestLookup(t *testing.T) {
	home := isolate(t)
	dir := t.TempDir()
	user := filepath.Join(home, "modern", "index.html")
	local := filepath.Join(dir, "modern", "index.html")
	put(t, user, "user")
	put(t, local, "local")
	for _, tc := range []struct{ path, want string }{{local, "local"}, {user, "user"}, {"", "<!doctype html>"}} {
		snapshot, err := PrepareHTML("modern", dir, "", map[string]any{})
		page, path := snapshot.HTML, snapshot.TemplatePath
		if err != nil || path != tc.path || !strings.HasPrefix(string(page), tc.want) {
			t.Fatalf("path %q, err %v, want %q", path, err, tc.path)
		}
		if path != "" {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestRejectedTemplates(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	for _, name := range []string{"", ".", "..", "../modern", `..\modern`, "x/y", dir, "unavailable", "C:relative", "test\x1b"} {
		if _, err := PrepareHTML(name, dir, "", nil); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	path := filepath.Join(dir, "modern", "index.html")
	for _, src := range []string{"{{", "prefix {{index .private 100}}"} {
		put(t, path, src)
		snap, err := PrepareHTML("modern", dir, "", map[string]any{"private": "secret"})
		page := snap.HTML
		if err == nil || strings.Contains(err.Error(), "secret") || page != nil {
			t.Errorf("bad failure: %v %q", err, page)
		}
	}
}

func TestCustom(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	put(t, filepath.Join(dir, "brief", "index.html"), "<h1>{{.basics.name}}</h1>{{with .custom.motto}}<p>{{.}}</p>{{end}}{{range .work}}{{.team}}{{end}}")
	doc := map[string]any{"basics": map[string]any{"name": "Sam"}, "custom": map[string]any{"motto": "<Go>"}, "work": []any{map[string]any{"team": "R&D"}}}
	snap, err := PrepareHTML("brief", dir, "", doc)
	page := snap.HTML
	if err != nil || string(page) != "<h1>Sam</h1><p>&lt;Go&gt;</p>R&amp;D" {
		t.Fatalf("%v %s", err, page)
	}
}

func TestModern(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	initial, err := PrepareHTML("modern", dir, "", map[string]any{"basics": map[string]any{}})
	empty := initial.HTML
	if err != nil || bytes.Contains(empty, []byte("<section")) || bytes.Contains(empty, []byte("&lt;no value&gt;")) {
		t.Fatalf("empty CV: %v %s", err, empty)
	}
	doc := map[string]any{"basics": map[string]any{"name": "Alex Example", "label": "Software Engineer", "custom": "hidden", "url": "javascript:alert(1)"}, "work": []any{map[string]any{"name": "Example Studio", "position": "Developer", "team": "hidden", "summary": "<script>"}}}
	for k, field := range map[string]string{"volunteer": "organization", "education": "institution", "awards": "title", "certificates": "issuer", "publications": "publisher", "skills": "name", "languages": "language", "interests": "name", "references": "reference"} {
		doc[k] = []any{map[string]any{field: "test-" + k}}
	}
	doc["projects"] = []any{map[string]any{"name": "test-projects", "startDate": "2022", "endDate": "2024"}}
	snap, err := PrepareHTML("modern", dir, "", doc)
	if err != nil {
		t.Fatal(err)
	}
	page := snap.HTML
	for _, want := range []string{"<time>2022 – 2024</time><h3>test-projects</h3>", "@page { size: A4", "@media print", "break-inside: avoid"} {
		if !bytes.Contains(page, []byte(want)) {
			t.Errorf("missing %s", want)
		}
	}
	for _, s := range []string{"Alex Example", "Software Engineer", "Example Studio", "Developer", "&lt;script&gt;", "<style>", "test-volunteer", "test-education", "test-awards", "test-certificates", "test-publications", "test-skills", "test-languages", "test-interests", "test-references"} {
		if !bytes.Contains(page, []byte(s)) {
			t.Errorf("missing %s", s)
		}
	}
	if bytes.Contains(page, []byte("hidden")) || bytes.Contains(page, []byte(`href="javascript:`)) {
		t.Error("unexpected private field or unsafe link")
	}
}
