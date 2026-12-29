package importer

import (
	"archive/zip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func createDOCX(t *testing.T, body string) string {
	t.Helper()
	return testWordFile(t, body, nil)
}
func testWordFile(t *testing.T, body string, parts map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cv.DOCX")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	if parts == nil {
		parts = map[string]string{}
	}
	parts[typesPart] = `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`
	parts[mainPart] = `<w:document xmlns:w="` + wordNS + `"><w:body>` + body + `</w:body></w:document>`
	for name, s := range parts {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDOCXBlocks(t *testing.T) {
	path := testWordFile(t, `
 <w:p><w:pPr><w:pStyle w:val="Section"/></w:pPr><w:r><w:t>Work</w:t></w:r><w:r><w:t>ing</w:t><w:tab/><w:t>here</w:t><w:br/><w:t>now</w:t></w:r></w:p>
 <w:tbl><w:tr><w:tc><w:p><w:t>Company</w:t></w:p></w:tc><w:tc><w:p><w:t>2010</w:t></w:p></w:tc></w:tr>
 <w:tr><w:tc><w:p><w:t>Other</w:t></w:p></w:tc></w:tr></w:tbl>
 <w:p><w:txbxContent><w:p><w:t>Box</w:t></w:p></w:txbxContent><w:t>Text</w:t></w:p>`,
		map[string]string{
			"word/header1.xml":             `<w:hdr xmlns:w="` + wordNS + `"><w:p><w:t>Hello</w:t></w:p></w:hdr>`,
			"word/footer1.xml":             `<w:ftr xmlns:w="` + wordNS + `"><w:p><w:t>Bye</w:t></w:p></w:ftr>`,
			"word/_rels/document.xml.rels": `<Relationships><Relationship TargetMode="External" Target="https://invalid.example"/></Relationships>`,
		})
	got, err := readDOCX(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []Block{
		{Text: "Hello", Source: "word/header1.xml:1"},
		{Text: "Working\there\nnow", Source: mainPart + ":1", Style: "Section"},
		{Text: "Company", Source: mainPart + ":2", Table: 1, Row: 1, Col: 1},
		{Text: "2010", Source: mainPart + ":3", Table: 1, Row: 1, Col: 2},
		{Text: "Other", Source: mainPart + ":4", Table: 1, Row: 2, Col: 1},
		{Text: "Box", Source: mainPart + ":6", Review: true},
		{Text: "Text", Source: mainPart + ":5"},
		{Text: "Bye", Source: "word/footer1.xml:1"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("blocks = %#v", got)
	}
}

func TestDOCXInvalid(t *testing.T) {
	huge := filepath.Join(t.TempDir(), "too-large")
	if err := os.WriteFile(huge, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(huge, 16<<20+1); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		huge, createDOCX(t, "<sensitive>"),
		createDOCX(t, strings.Repeat("<w:p>", 128)+strings.Repeat("</w:p>", 128)),
		testWordFile(t, "", map[string]string{"word/vbaProject.bin": ""}),
		testWordFile(t, "", map[string]string{"word/media/image.png": strings.Repeat("x", 32<<20)}),
	} {
		if out, err := readDOCX(path); err == nil || out != nil || strings.Contains(err.Error(), "sensitive") {
			t.Errorf("invalid document returned %v, %v", out, err)
		}
	}
}
