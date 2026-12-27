package resume

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeCV(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadErrors(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "folder.yaml")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{dir, filepath.Join(dir, "missing.yml"), writeCV(t, "empty.json", " \n"), writeCV(t, "cv.txt", "{}")} {
		if _, err := Load(path); err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("%s: %v", path, err)
		}
	}
}

func TestInvalidDocuments(t *testing.T) {
	for _, tc := range []struct{ ext, data, want string }{
		{"json", `{"a":{"secret":1,"secr\u0065t":2}}`, "duplicate"},
		{"json", "{} {}", "byte"},
		{"json", `{"name":"secret",}`, "byte"},
		{"json", "null", "object"},
		{"yaml", "a: {secret: 1, secret: 2}", "duplicate"},
		{"yml", "a: [secret,\n b: [", "line"},
		{"yaml", "a: 1\n---\nb: 2", "one YAML"},
		{"yaml", "a: {2: secret}", "text key"},
		{"yaml", "a: .inf", "line"},
		{"yaml", "[]", "object"},
	} {
		_, err := Load(writeCV(t, "cv."+tc.ext, tc.data))
		if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "secret") {
			t.Errorf("%s want %q, got %v", tc.ext, tc.want, err)
		}
	}
}

func TestEquivalentDocuments(t *testing.T) {
	const y = `work:
  - startDate: 2020-03-04
    endDate: "2024"
    projects: [one, two]
custom:
  nested: [true, null, 9007199254740993123, 0.1234567890123456789]
`
	const j = `{"work":[{"startDate":"2020-03-04","endDate":"2024","projects":["one","two"]}],"custom":{"nested":[true,null,9007199254740993123,0.1234567890123456789]}}`
	want := map[string]any{"work": []any{map[string]any{"startDate": "2020-03-04", "endDate": "2024", "projects": []any{"one", "two"}}}, "custom": map[string]any{"nested": []any{true, nil, json.Number("9007199254740993123"), json.Number("0.1234567890123456789")}}}
	for name, source := range map[string]string{"cv.yaml": y, "cv.yml": y, "cv.json": j} {
		got, err := Load(writeCV(t, name, source))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: %#v %v", name, got, err)
		}
		b, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		again, err := Load(writeCV(t, "roundtrip.json", string(b)))
		if err != nil || !reflect.DeepEqual(again, want) {
			t.Fatalf("round trip: %#v %v", again, err)
		}
	}
}

func TestMarkdown(t *testing.T) {
	for _, header := range []string{"", "---\r\nbasics: {name: Example}\r\ncustom: {team: Test}\r\n---\r\n"} {
		doc, err := Load(writeCV(t, "cv.MD", header+"**Go**\n"))
		if err != nil || Validate(doc) != nil || doc["basics"].(map[string]any)["summary"] != "**Go**\n" {
			t.Fatal(doc, err)
		}
		if header != "" && (doc["basics"].(map[string]any)["name"] != "Example" || doc["custom"].(map[string]any)["team"] != "Test") {
			t.Fatal(doc)
		}
	}
	for _, raw := range []string{"---\nsecret", "---\nbasics: secret\n---\nbody", "---\nbasics: {summary: secret}\n---\nbody", "---\na: secret\na: secret\n---\nbody", "---\n{}\n---\n ", "\xff"} {
		if _, err := Load(writeCV(t, "cv.md", raw)); err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("unexpected error %v", err)
		}
	}
}
