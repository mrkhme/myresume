package render

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/resume"
)

func TestWordStarter(t *testing.T) {
	home, dir := isolate(t), t.TempDir()
	put(t, filepath.Join(home, "brief", "index.html"), "user")
	for _, flat := range []bool{false, true} {
		name := "brief"
		if flat {
			name = "kort"
		}
		if err := Init(dir, name, "docx", flat); err != nil {
			t.Fatal(err)
		}
		files, err := os.ReadDir(filepath.Join(dir, name))
		if err != nil || len(files) != 1 || files[0].Name() != "index.docx" {
			t.Fatal(files, err)
		}
		if err := Init(dir, name, "docx", flat); err == nil {
			t.Fatal("replaced existing template")
		}
	}
	put(t, filepath.Join(dir, "kort", "VERSION"), "2")
	list, err := List(dir)
	if err != nil || !slices.Contains(list, Info{"brief", "docx", "-", "workspace"}) || !slices.Contains(list, Info{"kort", "docx", "2", "workspace"}) {
		t.Fatal(list, err)
	}
	s, err := PrepareBuild("brief", dir, "", map[string]any{"basics": map[string]any{"name": "Jane"}}, []string{"docx"})
	if err != nil || s.Type != "docx" || !slices.Contains(s.Dependencies, filepath.Join(dir, "brief", "index.docx")) {
		t.Fatal(err)
	}
	p, err := openWord(s.DOCX)
	if err != nil || !bytes.Contains(p.parts[p.main], []byte("Jane")) {
		t.Fatal("missing name", err)
	}
	for _, formats := range [][]string{nil, {"html"}, {"md"}, {"pdf"}, {"docx", "html"}} {
		if err := CheckFormats("brief", dir, formats); err == nil {
			t.Fatal("accepted", formats)
		}
	}
	for _, kind := range []string{"md", "html"} {
		put(t, filepath.Join(dir, "brief", "index."+kind), "conflict")
		_, err := List(dir)
		for _, err := range []error{err, CheckFormats("brief", dir, []string{"docx"})} {
			for _, part := range []string{"brief", "index.docx", "index.md", "index." + kind} {
				if err == nil || !strings.Contains(err.Error(), part) {
					t.Fatal("missing conflict", part, err)
				}
			}
		}
	}
}

func wordBody(s string) []byte {
	return []byte(`<w:document xmlns:w="` + wordNS + `"><w:body>` + s + "</w:body></w:document>")
}
func paragraph(s string) string { return "<w:p><w:r><w:t>" + s + "</w:t></w:r></w:p>" }
func row(a, b string) string {
	return "<w:tr><w:tc>" + paragraph(a) + "</w:tc><w:tc>" + paragraph(b) + "</w:tc></w:tr>"
}

func TestWordFields(t *testing.T) {
	body := paragraph("{{with .basics}}") + `<w:p><w:r><w:rPr><w:b/></w:rPr><w:t>Hi {{.na</w:t></w:r><w:r><w:t>me}}! {{.x}} {{.y}}</w:t></w:r></w:p>` + paragraph("{{end}}") +
		paragraph("{{.custom.public}}") + "<w:tbl>" + row("Skills", "Level") + row("{{range .skills}}", "") + row("{{.name}}", "{{.level}}") + row("{{end}}", "") + "</w:tbl>"
	doc := map[string]any{"basics": map[string]any{"name": "Zoë & Jan <Go>", "y": "yes"}, "custom": map[string]any{"public": "**Hi**\r\nTwo", "private": "SECRET"}, "skills": []any{map[string]any{"name": "Go", "level": "Advanced"}, map[string]any{"name": "SQL"}}}
	result, err := fillWord(wordBody(body), doc)
	if err != nil {
		t.Fatal(err)
	}
	out := string(result)
	for _, want := range []string{"Hi Zoë &amp; Jan &lt;Go&gt;</w:t></w:r>", "!  yes", "<w:b/>", "**Hi**</w:t><w:br", ">Two<", ">Go<", ">Advanced<", ">SQL<"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s: %s", want, out)
		}
	}
	if strings.Contains(out, "SECRET") || strings.Contains(out, "{{") || strings.Count(out, "<w:tr>") != 3 {
		t.Fatal(out)
	}
	result, err = fillWord(wordBody(body), nil)
	if err != nil || strings.Count(string(result), "<w:tr>") != 1 {
		t.Fatal("expected only heading", err)
	}
}

func TestWordBadBlocks(t *testing.T) {
	start, end := "{{range .skills}}", "{{end}}"
	for _, body := range []string{paragraph("{{.}}"), paragraph("{{.skills}}"), paragraph("{{bogus .}}"), paragraph("{{.x"), paragraph(start), paragraph(end), paragraph("prefix " + start), paragraph(start) + paragraph(end),
		"<w:tbl>" + row(start, "") + "</w:tbl><w:tbl>" + row(end, "") + "</w:tbl>",
		"<w:tbl>" + row(start, "occupied") + row(end, "") + "</w:tbl>"} {
		_, err := fillWord(wordBody(body), map[string]any{"skills": map[string]any{"note": "SECRET"}})
		if err == nil || strings.Contains(err.Error(), "SECRET") {
			t.Fatal(body, err)
		}
	}
	_, err := fillWord(wordBody(paragraph(start)+paragraph(end)), map[string]any{"skills": make([]any, maxSteps)})
	if err == nil {
		t.Fatal("unbounded repetitions")
	}
}

func TestWordPackage(t *testing.T) {
	starter, err := sources.ReadFile("starter/index.docx")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := openWord(starter[:20]); err == nil {
		t.Fatal("accepted broken ZIP")
	}
	if _, err := readLimited(strings.NewReader("123"), 2); err == nil {
		t.Fatal("size limit")
	}
	for _, bad := range []string{"../escape", "/absolute", "duplicate", "macro", "object", "external", "xml", "missing", "depth", "too many", "field", "unsafe link"} {
		t.Run(bad, func(t *testing.T) {
			p, err := openWord(starter)
			if err != nil {
				t.Fatal(err)
			}
			var b bytes.Buffer
			z := zip.NewWriter(&b)
			add := func(name string, data []byte) {
				f, err := z.Create(name)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = f.Write(data); err != nil {
					t.Fatal(err)
				}
			}
			switch bad {
			case "duplicate":
				add(p.main, p.parts[p.main])
			case "macro":
				p.parts["word/vbaProject.bin"] = []byte("macro")
			case "object":
				p.parts[p.main] = wordBody("<w:object/>")
			case "field":
				p.parts[p.main] = wordBody("<w:instrText/>")
			case "external":
				p.parts["_rels/.rels"] = bytes.Replace(p.parts["_rels/.rels"], []byte("Target="), []byte(`TargetMode="External" Target=`), 1)
			case "unsafe link":
				p.parts["_rels/.rels"] = bytes.Replace(p.parts["_rels/.rels"], []byte("word/document.xml"), []byte("../../word/document.xml"), 1)
			case "xml":
				p.parts["word/styles.xml"] = []byte("<oops>")
			case "missing":
				delete(p.parts, p.main)
			case "depth":
				p.parts[p.main] = wordBody(strings.Repeat("<x>", maxDepth) + strings.Repeat("</x>", maxDepth))
			case "too many":
				for i := range maxParts {
					add(string(rune(0x100+i))+".xml", []byte("<x/>"))
				}
			default:
				add(bad+".xml", []byte("<x/>"))
			}
			for name, data := range p.parts {
				add(name, data)
			}
			if err := z.Close(); err != nil {
				t.Fatal(err)
			}
			if _, err := renderWord(b.Bytes(), nil); err == nil {
				t.Fatal("accepted invalid package")
			}
		})
	}
}

func TestWordLocalMedia(t *testing.T) {
	data, err := sources.ReadFile("starter/index.docx")
	if err != nil {
		t.Fatal(err)
	}
	p, err := openWord(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"[Content_Types].xml", "_rels/.rels"} {
		p.parts[part] = bytes.ReplaceAll(p.parts[part], []byte("document.xml"), []byte("cv.xml"))
	}
	p.parts["word/cv.xml"] = p.parts[p.main]
	delete(p.parts, p.main)
	p.parts["[Content_Types].xml"] = bytes.Replace(p.parts["[Content_Types].xml"], []byte("</Types>"), []byte(`<Default Extension="png" ContentType="image/png"/></Types>`), 1)
	p.parts["word/_rels/cv.xml.rels"] = bytes.Replace(p.parts["word/_rels/document.xml.rels"], []byte("</Relationships>"), []byte(`<Relationship Id="rId3" Target="media/img.png" Type="`+officeNS+`image"/></Relationships>`), 1)
	delete(p.parts, "word/_rels/document.xml.rels")
	media := "word/media/img.png"
	p.parts[media] = []byte("\x89PNG\r\n\x1a\n")
	data, err = p.encode()
	if err != nil {
		t.Fatal(err)
	}
	output, err := renderWord(data, map[string]any{"basics": map[string]any{"name": "Jane"}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := openWord(output)
	if err != nil || got.main != "word/cv.xml" || !bytes.Contains(got.parts[got.main], []byte("Jane")) || !bytes.Equal(got.parts[media], p.parts[media]) {
		t.Fatal("main document or image missing", err)
	}
}

func TestWordDesigns(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	doc, err := resume.Load("../workspace/resume.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc["custom"] = map[string]any{"note": "SECRET"}
	var first []byte
	for _, name := range []string{"modern-docx", "classic-docx"} {
		build := func(template string, cv map[string]any) []byte {
			s, err := PrepareBuild(template, dir, "", cv, []string{"docx"})
			if err != nil {
				t.Fatal(err)
			}
			return s.DOCX
		}
		read := func(data []byte) wordPackage {
			p, err := openWord(data)
			if err != nil {
				t.Fatal(err)
			}
			for key, part := range p.parts {
				if bytes.Contains(part, []byte("SECRET")) || bytes.Contains(part, []byte("{{")) {
					t.Fatalf("unexpected content in %s", key)
				}
			}
			return p
		}
		data := build(name, doc)
		p := read(data)
		body := string(p.parts[p.main])
		prev := -1
		for _, want := range []string{"John Doe", "Software Engineer", "john.doe@example.com", "Profile", "Experience", "Example Studio", "Added a waiting list", "Reduced nightly", "Sample Labs", "Education", "Sample College", "Skills", "PostgreSQL", "Languages", "Dutch"} {
			pos := strings.Index(body, want)
			if pos <= prev {
				t.Fatal(name, want, body)
			}
			prev = pos
		}
		if first != nil && !bytes.Equal(first, p.parts[p.main]) {
			t.Fatal("different field selections")
		}
		first = p.parts[p.main]
		styles := string(p.parts["word/styles.xml"])
		modern := name == "modern-docx"
		if !strings.Contains(styles, "<w:keepNext/>") || !strings.Contains(styles, "<w:numPr>") || !strings.Contains(string(p.parts["word/numbering.xml"]), "bullet") || strings.Contains(styles, "153E68") != modern || strings.Contains(styles, `w:val="left"`) != modern || strings.Contains(styles, `w:val="center"`) == modern || strings.Contains(styles, "<w:bottom") == modern {
			t.Fatal(name, "invalid styles")
		}
		short := read(build(name, map[string]any{"basics": map[string]any{"name": "Jo"}}))
		if strings.Contains(string(short.parts[short.main]), "Languages") {
			t.Fatal("empty section")
		}
		put(t, filepath.Join(dir, name, "index.html"), "ignored")
		for _, flat := range []bool{false, true} {
			local := name + "-copy"
			if flat {
				local += "-flat"
			}
			if err := InitFrom(dir, local, name, flat); err != nil {
				t.Fatal(err)
			}
			want, err := sources.ReadFile(name + "/index.docx")
			if err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join(dir, local, "index.docx"))
			if err != nil || !bytes.Equal(got, want) || !bytes.Equal(data, build(local, doc)) {
				t.Fatal("copy differs", name, err)
			}
		}
	}
}
