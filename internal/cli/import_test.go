package cli

import (
	"archive/zip"
	"os"
	"strings"
	"testing"
)

func TestImportCommand(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", t.TempDir())
	f, err := os.Create("input.docx")
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for name, body := range map[string]string{
		"[Content_Types].xml": `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`,
		"word/document.xml":   `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>private@example.org</w:t></w:r></w:p><w:p><w:r><w:t>??? uncertain</w:t></w:r></w:p></w:body></w:document>`,
	} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	args := []string{"import", "input.docx", "-o", "cv.yaml"}
	for _, extra := range [][]string{{"--ocr"}} {
		code, out, diag := invoke(append(args, extra...)...)
		if code == 0 || out != "" || diag == "" || strings.Contains(diag, "private") {
			t.Fatal(extra, out, diag)
		}
		if _, err := os.Stat("cv.yaml"); !os.IsNotExist(err) {
			t.Fatal("unexpected output")
		}
	}
	code, out, diag := invoke(args...)
	if code != 0 || !strings.Contains(out, "review points: 1") || strings.Contains(out+diag, "private") {
		t.Fatal(code, out, diag)
	}
	if code, _, _ := invoke("validate", "cv.yaml"); code != 0 {
		t.Fatal("invalid YAML")
	}
	if code, _, _ := invoke(args...); code == 0 {
		t.Fatal("overwritten")
	}
	if code, out, diag := invoke("import", "input.docx", "-o", "quiet.yml", "-q"); code != 0 || out+diag != "" {
		t.Fatal(out, diag)
	}
	if err := os.WriteFile("old.doc", []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if code, out, diag := invoke("import", "old.doc", "-o", "old.yaml"); code == 0 || out != "" || strings.Contains(diag, "private") || !strings.Contains(diag, "DOCX") {
		t.Fatal(out, diag)
	}
}
