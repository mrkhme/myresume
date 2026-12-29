package editor

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/chromium"
)

const original = "# comment\nbasics:\n  name: Reader\n"

func example(t *testing.T) *controller {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	path := filepath.Join(dir, "example.yml")
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := open(path, "modern", dir)
	if err != nil {
		t.Fatal(err)
	}
	c.pdf = func(context.Context, []byte) ([]byte, error) {
		t.Fatal("unexpected PDF generation")
		return nil, nil
	}
	return c
}

func (c *controller) send(t *testing.T, action, text, name string) response {
	t.Helper()
	raw, _ := json.Marshal(map[string]string{"action": action, "text": text, "name": name})
	var r response
	if err := json.Unmarshal([]byte(c.handle(string(raw))), &r); err != nil || r.Action != action {
		t.Fatalf("%s response: %+v, %v", action, r, err)
	}
	return r
}

func checkFile(t *testing.T, path, want string) {
	t.Helper()
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatalf("read %s: %q, %v", path, data, err)
	}
}

func TestPreview(t *testing.T) {
	c := example(t)
	if r := c.send(t, "load", "", ""); r.Text != original || r.Name != "example.yml" {
		t.Fatal(r)
	}
	if r := c.send(t, "preview", original, ""); !strings.Contains(r.HTML, "Reader") {
		t.Fatal(r.Error)
	}
	for text, want := range map[string]string{
		"a: 1\na: 2": "duplicate", "basics: {name: 2}": "basics.name", "a: [": "YAML",
	} {
		if r := c.send(t, "preview", text, ""); !strings.Contains(r.Error, want) || r.HTML != "" {
			t.Fatalf("expected %s and no replacement preview: %v", want, r)
		}
	}
	if r := c.send(t, "preview", "basics: {name: Writer}", ""); !strings.Contains(r.HTML, "Writer") {
		t.Fatal(r.Error)
	}
	checkFile(t, c.path, original)
}

func TestSave(t *testing.T) {
	c := example(t)
	c.send(t, "dirty", "", "")
	if !c.dirty() {
		t.Fatal("no close warning")
	}
	text := original + "# edit\n"
	if r := c.send(t, "save", text, ""); r.Error != "" || c.dirty() {
		t.Fatal(r)
	}
	checkFile(t, c.path, text)
	if err := os.WriteFile(c.path, []byte("external"), 0600); err != nil {
		t.Fatal(err)
	}
	c.send(t, "dirty", "", "")
	if r := c.send(t, "save", original, ""); r.Error == "" || !c.dirty() {
		t.Fatal("external change lost")
	}
	checkFile(t, c.path, "external")
}

func TestSourceAndSaveGuards(t *testing.T) {
	c := example(t)
	dir := filepath.Dir(c.path)
	for _, name := range []string{"config.json", "binary.yml"} {
		path := filepath.Join(dir, name)
		data := []byte("{}")
		if name == "binary.yml" {
			data = []byte{0xff}
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := open(path, "modern", dir); err == nil {
			t.Fatal("opened unsupported input", name)
		}
	}
	for _, raw := range []string{`{"action":"save"}`, `{"action":"save","text":null}`, `{"action":"save","text":""`} {
		if !strings.Contains(c.handle(raw), `"error"`) {
			t.Fatal("accepted malformed request")
		}
	}
	checkFile(t, c.path, original)
	if r := c.send(t, "save", "a: b\r\n", ""); r.Error != "" {
		t.Fatal(r)
	}
	if r := c.send(t, "save", "a: c\n", ""); r.Error != "" {
		t.Fatal(r)
	}
	checkFile(t, c.path, "a: c\r\n")
}

func TestExport(t *testing.T) {
	c := example(t)
	for _, name := range []string{"../outside.pdf", "cv.yaml", "dir\\cv.pdf", ""} {
		if r := c.send(t, "pdf", original, name); r.Error == "" {
			t.Fatal(name)
		}
	}
	if r := c.send(t, "pdf", "a: [", "cv.pdf"); r.Error == "" {
		t.Fatal("invalid draft exported")
	}
	c.pdf = chromium.PDF
	if r := c.send(t, "pdf", original, "cv.pdf"); !strings.Contains(r.Error, "myresume setup") {
		t.Fatal(r)
	}
	c.pdf = func(_ context.Context, page []byte) ([]byte, error) {
		if !strings.Contains(string(page), "Writer") {
			t.Fatal("not the latest draft")
		}
		return []byte("pdf"), nil
	}
	c.send(t, "dirty", "", "")
	if r := c.send(t, "pdf", "basics: {name: Writer}", "cv.pdf"); r.Error != "" || !c.dirty() {
		t.Fatal(r)
	}
	if r := c.send(t, "pdf", "basics: {name: Writer}", "cv.pdf"); r.Error == "" {
		t.Fatal("existing PDF replaced")
	}
	checkFile(t, filepath.Join(filepath.Dir(c.path), "cv.pdf"), "pdf")
	checkFile(t, c.path, original)
}
