package render

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
)

const (
	maxArchive  = 16 << 20
	maxExpanded = 32 << 20
	maxParts    = 512
	maxDepth    = 128
	maxElements = 200000
	wordNS      = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	relNS       = "http://schemas.openxmlformats.org/package/2006/relationships"
	typeNS      = "http://schemas.openxmlformats.org/package/2006/content-types"
	officeNS    = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
	mainType    = "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"
)

func readLimited(r io.Reader, limit int) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	if err != nil {
		return nil, errors.New("cannot read DOCX data")
	}
	if len(data) > limit {
		return nil, errors.New("DOCX size limit exceeded")
	}
	return data, nil
}

func readWordFile(name string) ([]byte, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readLimited(f, maxArchive)
}

type wordPackage struct {
	parts               map[string][]byte
	main                string
	defaults, overrides map[string]string
}

func openWord(data []byte) (wordPackage, error) {
	p := wordPackage{parts: map[string][]byte{}, defaults: map[string]string{}, overrides: map[string]string{}}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(data) > maxArchive || len(z.File) > maxParts {
		return p, errors.New("invalid or oversized DOCX archive")
	}
	remaining := maxExpanded
	seen := map[string]bool{}
	for _, f := range z.File {
		name := strings.TrimSuffix(f.Name, "/")
		key := strings.ToLower(name)
		if name == "." || !fs.ValidPath(name) || strings.ContainsAny(name, "\\:%?#\x00") || seen[key] || !f.Mode().IsRegular() && !f.Mode().IsDir() {
			return p, errors.New("unsafe or duplicate DOCX part")
		}
		seen[key] = true
		if f.FileInfo().IsDir() {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return p, errors.New("invalid DOCX part")
		}
		part, err := readLimited(r, remaining)
		r.Close()
		if err != nil {
			return p, err
		}
		p.parts[name] = part
		remaining -= len(part)
	}
	if err := p.inspect("[Content_Types].xml"); err != nil {
		return p, err
	}
	for name := range p.parts {
		if name == "[Content_Types].xml" {
			continue
		}
		ext := strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
		kind := p.overrides["/"+name]
		if kind == "" {
			kind = p.defaults[ext]
		}
		switch kind {
		case "image/png", "image/jpeg", "image/gif", "image/bmp", "image/tiff", "image/x-emf", "image/x-wmf":
			if !slices.Contains([]string{"png", "jpeg", "jpg", "gif", "bmp", "tif", "tiff", "emf", "wmf"}, ext) {
				return p, errors.New("invalid DOCX image part")
			}
		case "application/vnd.openxmlformats-package.relationships+xml":
			if ext != "rels" {
				return p, errors.New("invalid DOCX relationships")
			}
			if err := p.inspect(name); err != nil {
				return p, err
			}
		default:
			if ext != "xml" || !safeXMLType(kind) {
				return p, errors.New("unsupported DOCX content type")
			}
			if err := p.inspect(name); err != nil {
				return p, err
			}
		}
	}
	if p.main == "" || p.overrides["/"+p.main] != mainType || p.parts[p.main] == nil {
		return p, errors.New("missing DOCX main document")
	}
	return p, nil
}

func safeXMLType(t string) bool {
	return t == "application/xml" || strings.HasPrefix(t, "application/vnd.openxmlformats-") && strings.HasSuffix(t, "+xml")
}

func (p *wordPackage) relation(name string, a map[string]string) error {
	target, kind := a["Target"], a["Type"]
	if (a["TargetMode"] != "" && a["TargetMode"] != "Internal") || target == "" || strings.ContainsAny(target, "\\:%?#\x00") || strings.HasPrefix(target, "//") {
		return errors.New("external or unsafe DOCX relationship")
	}
	switch kind {
	case officeNS + "officeDocument", officeNS + "styles", officeNS + "numbering", officeNS + "settings", officeNS + "webSettings",
		officeNS + "fontTable", officeNS + "theme", officeNS + "header", officeNS + "footer", officeNS + "footnotes", officeNS + "endnotes",
		officeNS + "image", officeNS + "extended-properties", officeNS + "custom-properties", officeNS + "customXml", officeNS + "customXmlProps", officeNS + "comments",
		"http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties",
		"http://schemas.openxmlformats.org/package/2006/relationships/metadata/thumbnail",
		"http://schemas.microsoft.com/office/2007/relationships/stylesWithEffects":
	default:
		return errors.New("unsupported DOCX relationship")
	}
	if strings.HasPrefix(target, "/") {
		target = target[1:]
	} else {
		target = path.Join(path.Dir(path.Dir(name)), target)
	}
	if !fs.ValidPath(target) || p.parts[target] == nil {
		return errors.New("invalid DOCX relationship target")
	}
	if kind == officeNS+"officeDocument" {
		if name != "_rels/.rels" || p.main != "" {
			return errors.New("invalid DOCX main relationship")
		}
		p.main = target
	}
	return nil
}

// Inspect all XML parts, including static headers and metadata.
func (p *wordPackage) inspect(name string) error {
	d := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(p.parts[name], []byte("\xef\xbb\xbf"))))
	depth, elements := 0, 0
	ids := map[string]bool{}
	metadata := name == "[Content_Types].xml" || strings.HasSuffix(strings.ToLower(name), ".rels")
	invalid := func() error { return fmt.Errorf("invalid DOCX XML in %q at byte %d", name, d.InputOffset()) }
	for {
		tok, err := d.Token()
		if err == io.EOF && depth == 0 && elements > 0 {
			return nil
		}
		if err != nil {
			return invalid()
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			elements++
			if depth > maxDepth || depth == 1 && elements > 1 || elements > maxElements {
				return invalid()
			}
			switch t.Name.Local {
			case "object", "OLEObject", "control", "altChunk", "fldSimple", "fldChar", "instrText", "delInstrText", "subDoc", "attachedTemplate", "script", "binData":
				return errors.New("active DOCX content")
			}
			seen := map[xml.Name]bool{}
			for _, a := range t.Attr {
				if seen[a.Name] {
					return invalid()
				}
				seen[a.Name] = true
				if (a.Name.Local == "src" || a.Name.Local == "href") && !strings.HasPrefix(a.Value, "#") {
					return errors.New("unsafe DOCX reference")
				}
			}
			if !metadata {
				continue
			}
			attrs := map[string]string{}
			for _, a := range t.Attr {
				if _, ok := attrs[a.Name.Local]; ok {
					return invalid()
				}
				attrs[a.Name.Local] = a.Value
			}
			if name == "[Content_Types].xml" {
				if t.Name.Space != typeNS {
					return invalid()
				}
				switch {
				case depth == 1 && t.Name.Local == "Types":
				case depth == 2 && t.Name.Local == "Override":
					key := attrs["PartName"]
					if !strings.HasPrefix(key, "/") || attrs["ContentType"] == "" || p.overrides[key] != "" || p.parts[key[1:]] == nil {
						return invalid()
					}
					p.overrides[key] = attrs["ContentType"]
				case depth == 2 && t.Name.Local == "Default":
					key := strings.ToLower(attrs["Extension"])
					if key == "" || attrs["ContentType"] == "" || p.defaults[key] != "" {
						return invalid()
					}
					p.defaults[key] = attrs["ContentType"]
				default:
					return invalid()
				}
			} else {
				if t.Name.Space != relNS {
					return invalid()
				}
				if depth == 1 && t.Name.Local == "Relationships" {
					continue
				}
				id := attrs["Id"]
				if depth != 2 || t.Name.Local != "Relationship" || id == "" || ids[id] {
					return invalid()
				}
				ids[id] = true
				if err := p.relation(name, attrs); err != nil {
					return err
				}
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if (depth == 0 || metadata) && len(bytes.TrimSpace(t)) != 0 {
				return invalid()
			}
		case xml.Directive:
			return invalid()
		case xml.ProcInst:
			if t.Target != "xml" || elements > 0 {
				return invalid()
			}
		}
	}
}

func renderWord(data []byte, doc map[string]any) ([]byte, error) {
	p, err := openWord(data)
	if err != nil {
		return nil, err
	}
	body, err := fillWord(p.parts[p.main], doc)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.main, err)
	}
	p.parts[p.main] = body
	if err := p.inspect(p.main); err != nil {
		return nil, err
	}
	return p.encode()
}

func (p wordPackage) encode() ([]byte, error) {
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	remaining := maxExpanded
	for _, name := range slices.Sorted(maps.Keys(p.parts)) {
		remaining -= len(p.parts[name])
		if remaining < 0 {
			return nil, errors.New("DOCX output too large")
		}
		f, err := z.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err = f.Write(p.parts[name]); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	if out.Len() > maxArchive {
		return nil, errors.New("DOCX output too large")
	}
	return out.Bytes(), nil
}
