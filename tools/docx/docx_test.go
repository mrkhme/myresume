package docx_test

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mrkhme/myresume/internal/resume"
)

func TestEditableDocument(t *testing.T) {
	cv := map[string]any{
		"basics": map[string]any{"name": "Zoë & Jan", "label": "Developer <Go>"},
		"work":   []any{map[string]any{"name": "Example Studio", "position": "Engineer"}},
		"custom": map[string]any{"note": "PRIVATE"},
	}
	if err := resume.Validate(cv); err != nil {
		t.Fatal(err)
	}
	basics := cv["basics"].(map[string]any)
	job := cv["work"].([]any)[0].(map[string]any)
	var body bytes.Buffer
	body.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	for _, field := range []any{basics["name"], basics["label"], job["name"], job["position"]} {
		body.WriteString("<w:p><w:r><w:t>")
		if err := xml.EscapeText(&body, []byte(field.(string))); err != nil {
			t.Fatal(err)
		}
		body.WriteString("</w:t></w:r></w:p>")
	}
	body.WriteString("</w:body></w:document>")
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, part := range map[string]string{
		"[Content_Types].xml": `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`,
		"_rels/.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`,
		"word/document.xml": body.String(),
	} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(w, part); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	read := func(name string, v any) {
		t.Helper()
		f, err := r.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil || bytes.Contains(data, []byte("PRIVATE")) {
			t.Fatalf("invalid part %s: %v", name, err)
		}
		if err = xml.Unmarshal(data, v); err != nil {
			t.Fatal(err)
		}
	}
	var rel struct {
		Link struct {
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	var types struct {
		Part struct {
			Name string `xml:"PartName,attr"`
		} `xml:"Override"`
	}
	read("_rels/.rels", &rel)
	read("[Content_Types].xml", &types)
	if len(r.File) != 3 || rel.Link.Target != "word/document.xml" || types.Part.Name != "/"+rel.Link.Target {
		t.Fatal("invalid document reference")
	}
	var doc struct {
		Paragraphs []struct {
			Text string `xml:"r>t"`
		} `xml:"body>p"`
	}
	read(rel.Link.Target, &doc)
	var got []string
	for _, p := range doc.Paragraphs {
		got = append(got, p.Text)
	}
	if !reflect.DeepEqual(got, []string{"Zoë & Jan", "Developer <Go>", "Example Studio", "Engineer"}) {
		t.Fatalf("paragraphs: %q", got)
	}
	if dir := os.Getenv("MYRESUME_TEST_DOCX_DIR"); dir != "" {
		f, err := os.CreateTemp(dir, "example-*.docx")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write(buf.Bytes()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
		t.Log(filepath.Clean(f.Name()))
	}
}
