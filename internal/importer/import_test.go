package importer

import (
	"bytes"
	"github.com/mrkhme/myresume/internal/resume"
	"path/filepath"
	"reflect"
	"testing"
)

func TestEncodeReview(t *testing.T) {
	doc := map[string]any{"basics": map[string]any{"name": "A: #B", "summary": "line\n# REVIEW: value"}}
	data, err := encode(doc, []string{"unknown\n---\nemail: foo\u0085# REVIEW: fake", "???\x00"})
	if err != nil || bytes.Count(data, []byte("\n# REVIEW: ")) != 2 {
		t.Fatalf("%s %v", data, err)
	}
	got, err := resume.DecodeYAML("cv.yaml", data)
	if err != nil || !reflect.DeepEqual(got, doc) {
		t.Fatal(got, err)
	}
	for _, bad := range []map[string]any{{}, {"basics": map[string]any{"email": "invalid"}}} {
		if _, err := encode(bad, nil); err == nil {
			t.Fatal("invalid import accepted")
		}
	}
}

func TestExclusiveImport(t *testing.T) {
	path := createDOCX(t, "<w:p><w:r><w:t>jane@example.org</w:t></w:r></w:p>")
	to := filepath.Join(t.TempDir(), "result.yml")
	results := make(chan error, 2)
	for range 2 {
		go func() { _, err := Import(t.Context(), path, to, Options{}); results <- err }()
	}
	a, b := <-results, <-results
	if (a == nil) == (b == nil) {
		t.Fatal(a, b)
	}
	if _, err := resume.Load(to); err != nil {
		t.Fatal(err)
	}
	if err := writeNew(filepath.Join(t.TempDir(), "missing", "out.yaml"), nil); err == nil {
		t.Fatal("missing parent")
	}
}
