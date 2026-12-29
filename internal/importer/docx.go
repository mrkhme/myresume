package importer

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

const (
	wordNS    = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	mainPart  = "word/document.xml"
	typesPart = "[Content_Types].xml"
)

var errDOCX = errors.New("invalid or unsupported DOCX document")

// Unlike printable templates, imported documents may contain external hyperlinks.
// Read only the text parts and never resolve a relationship target.
func readDOCX(path string) ([]Block, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 16<<20 {
		return nil, errDOCX
	}
	z, err := zip.NewReader(f, info.Size())
	if err != nil || len(z.File) > 512 {
		return nil, errDOCX
	}
	parts := make(map[string]*zip.File)
	var headers, footers []string
	remaining := uint64(32 << 20)
	for _, part := range z.File {
		name := part.Name
		if part.UncompressedSize64 > remaining || len(name) > 255 || parts[name] != nil || strings.Contains(strings.ToLower(name), "vbaproject") {
			return nil, errDOCX
		}
		remaining -= part.UncompressedSize64
		parts[name] = part
		if strings.HasSuffix(name, ".xml") {
			if strings.HasPrefix(name, "word/header") {
				headers = append(headers, name)
			}
			if strings.HasPrefix(name, "word/footer") {
				footers = append(footers, name)
			}
		}
	}
	slices.Sort(headers)
	slices.Sort(footers)
	var doc docxReader
	for _, name := range slices.Concat([]string{typesPart}, headers, []string{mainPart}, footers) {
		part := parts[name]
		if part == nil {
			return nil, errDOCX
		}
		r, err := part.Open()
		if err != nil {
			return nil, errDOCX
		}
		err = doc.readPart(name, r)
		r.Close()
		if err != nil {
			return nil, errDOCX
		}
	}
	return doc.blocks, nil
}

type docxReader struct {
	blocks           []Block
	tables, elements int
}

func (d *docxReader) readPart(name string, r io.Reader) error {
	dec := xml.NewDecoder(r)
	depth, tableDepth, boxDepth, skip, paragraph := 0, 0, 0, 0, 0
	var valid, root, text bool
	var cell Block
	var paragraphs []Block
	var lines []*strings.Builder
	for {
		token, err := dec.Token()
		if err == io.EOF && valid && depth == 0 {
			return nil
		}
		if err != nil {
			return errDOCX
		}
		switch t := token.(type) {
		case xml.Directive:
			return errDOCX
		case xml.StartElement:
			depth++
			d.elements++
			if depth > 128 || d.elements > 200000 {
				return errDOCX
			}
			if depth == 1 {
				if root {
					return errDOCX
				}
				root = true
				switch {
				case name == typesPart:
					if t.Name.Local != "Types" {
						return errDOCX
					}
				case name == mainPart:
					if t.Name.Local != "document" || t.Name.Space != wordNS {
						return errDOCX
					}
				default:
					valid = t.Name.Space == wordNS && (t.Name.Local == "hdr" || t.Name.Local == "ftr")
				}
			}
			if name == typesPart {
				var part, kind string
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "PartName":
						part = a.Value
					case "ContentType":
						kind = strings.ToLower(a.Value)
					}
				}
				if strings.Contains(kind, "macroenabled") || strings.Contains(kind, "vba") {
					return errDOCX
				}
				if part == "/"+mainPart && kind == "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml" {
					valid = true
				}
				continue
			}
			if skip != 0 {
				continue
			}
			if t.Name.Local == "Fallback" || t.Name.Space == wordNS && t.Name.Local == "del" {
				skip = depth
				continue
			}
			if t.Name.Space != wordNS {
				continue
			}
			i := len(paragraphs) - 1
			switch t.Name.Local {
			case "body":
				if depth == 2 && name == mainPart {
					valid = true
				}
			case "tbl":
				tableDepth++
				if tableDepth == 1 {
					d.tables++
					cell = Block{Table: d.tables}
				}
			case "tr":
				if tableDepth == 1 {
					cell.Row++
					cell.Col = 0
				}
			case "tc":
				if tableDepth == 1 {
					cell.Col++
				}
			case "txbxContent":
				boxDepth++
			case "p":
				paragraph++
				b := cell
				b.Source = fmt.Sprintf("%s:%d", name, paragraph)
				b.Review = boxDepth > 0 || tableDepth > 1
				paragraphs = append(paragraphs, b)
				lines = append(lines, new(strings.Builder))
			case "pStyle":
				for _, a := range t.Attr {
					if i >= 0 && a.Name.Local == "val" {
						paragraphs[i].Style = a.Value
					}
				}
			case "t":
				text = true
			case "tab":
				if i >= 0 {
					lines[i].WriteByte('\t')
				}
			case "br", "cr":
				if i >= 0 {
					lines[i].WriteByte('\n')
				}
			}
		case xml.CharData:
			if depth == 0 && strings.TrimSpace(strings.TrimPrefix(string(t), "\ufeff")) != "" {
				return errDOCX
			}
			if text && len(lines) > 0 && skip == 0 {
				lines[len(lines)-1].Write(t)
			}
		case xml.EndElement:
			depth--
			if skip > 0 {
				if depth < skip {
					skip = 0
				}
				continue
			}
			if t.Name.Space != wordNS || name == typesPart {
				continue
			}
			switch t.Name.Local {
			case "tbl":
				tableDepth--
				if tableDepth == 0 {
					cell = Block{}
				}
			case "txbxContent":
				boxDepth--
			case "t":
				text = false
			case "p":
				i := len(paragraphs) - 1
				b := paragraphs[i]
				b.Text = strings.TrimSpace(lines[i].String())
				if b.Text != "" {
					d.blocks = append(d.blocks, b)
				}
				paragraphs, lines = paragraphs[:i], lines[:i]
			}
		}
	}
}
