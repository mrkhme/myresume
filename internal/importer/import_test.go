package importer

import (
	"bytes"
	"context"
	"errors"
	"github.com/mrkhme/myresume/internal/resume"
	"os"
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

func TestLegacyProtection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.DOC")
	data := make([]byte, 512)
	copy(data, []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1})
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"failed", "cancel", "timeout", "symlink", "invalid", "missing"} {
		t.Run(mode, func(t *testing.T) {
			var tmp string
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			_, err := convertDOC(ctx, path, func(ctx context.Context, dir string) error {
				tmp = dir
				if _, ok := ctx.Deadline(); !ok {
					t.Fatal("no deadline")
				}
				out := filepath.Join(dir, "cv.docx")
				switch mode {
				case "failed":
					return errors.New("sensitive")
				case "cancel":
					cancel()
				case "timeout":
					return context.DeadlineExceeded
				case "symlink":
					if err := os.Symlink(path, out); err != nil {
						t.Skip(err)
					}
				case "invalid":
					return os.WriteFile(out, data, 0600)
				}
				return nil
			})
			if err != errDOC || tmp == "" {
				t.Fatal(err)
			}
			if _, err := os.Stat(tmp); !os.IsNotExist(err) {
				t.Fatal("temporary files remain")
			}
		})
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := readDOC(t.Context(), path); err != errDOC {
		t.Fatal(err)
	}
}
