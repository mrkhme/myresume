// Package render turns a validated CV into text, HTML, Markdown or DOCX.
package render

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// Snapshot holds ready-to-use pages and paths for changes that affect them.
type Snapshot struct {
	HTML, Print, Markdown, DOCX, Text []byte
	Type                              string
	TemplatePath                      string
	TemplateSource                    string
	LocalFiles                        []string // Selected template files, excluding CV images and lookup probes.
	EmbeddedFiles                     int
	ComponentPaths                    []string
	Dependencies                      []string
	CSSFiles                          map[string][sha256.Size]byte // Original bytes before URL rewriting.
	Assets                            map[string][]byte            // populated only for static sites
}

// PrepareHTML renders only the screen template.
func PrepareHTML(name, directory, sourcePath string, doc map[string]any) (Snapshot, error) {
	return Snapshot{}.prepare(name, directory, sourcePath, doc, nil, false)
}

// PrepareSite collects local files separately, with URLs relative to index.html.
func PrepareSite(name, directory, sourcePath string, doc map[string]any) (Snapshot, error) {
	return Snapshot{Assets: make(map[string][]byte)}.prepare(name, directory, sourcePath, doc, nil, false)
}

// PrepareBuild renders the requested formats from a single template selection.
func PrepareBuild(name, directory, sourcePath string, doc map[string]any, formats []string) (Snapshot, error) {
	return Snapshot{}.prepare(name, directory, sourcePath, doc, formats, false)
}

// CheckFormats checks a template selection without evaluating it against a CV.
func CheckFormats(name, directory string, formats []string) error {
	var s Snapshot
	_, err := s.lookup(name, directory)
	if err != nil {
		return err
	}
	return s.checkFormats(name, formats)
}

// A nil format list requires HTML. Publications also accept fixed text.
func (s Snapshot) checkFormats(name string, formats []string) error {
	if formats == nil && s.Type != "html" {
		return fmt.Errorf("template %q: expected an HTML template", name)
	}
	if s.Type != "txt" && slices.Contains(formats, "txt") {
		return fmt.Errorf("template %q does not support txt output", name)
	}
	if s.Type == "docx" && !slices.Equal(formats, []string{"docx"}) {
		return fmt.Errorf("template %q requires explicit docx output, got %v", name, formats)
	}
	if s.Type != "docx" && slices.Contains(formats, "docx") {
		return fmt.Errorf("template %q does not support docx output", name)
	}
	if s.Type == "html" && slices.Contains(formats, "md") {
		return fmt.Errorf("HTML template %q does not support md output", name)
	}
	return nil
}

func (s Snapshot) prepare(name, directory, sourcePath string, doc map[string]any, formats []string, publication bool) (Snapshot, error) {
	if sourcePath != "" {
		s.Dependencies = append(s.Dependencies, sourcePath)
	}
	data, err := s.lookup(name, directory)
	if err != nil {
		return Snapshot{}, err
	}
	if publication && (s.Type == "html" || s.Type == "txt") {
		formats = []string{s.Type, "pdf"}
	}
	if err := s.checkFormats(name, formats); err != nil {
		return Snapshot{}, err
	}
	if s.Type == "txt" {
		s.Text = plainText(name, doc)
		if slices.Contains(formats, "md") {
			s.Markdown = fencedText(s.Text)
		}
		if slices.Contains(formats, "pdf") || slices.Contains(formats, "html") {
			s.Print = textPage(s.Text)
			if slices.Contains(formats, "html") {
				s.HTML = s.Print
			}
		}
		return s, nil
	}
	if s.Type == "docx" {
		s.DOCX, err = renderWord(data, doc)
		if err != nil {
			return Snapshot{}, fmt.Errorf("template %q: %w", name, err)
		}
		return s, nil
	}
	s.ComponentPaths, err = ComponentFiles(s.TemplatePath)
	if err != nil {
		return Snapshot{}, err
	}
	s.Dependencies = append(s.Dependencies, s.ComponentPaths...)
	s.LocalFiles = append(s.LocalFiles, s.ComponentPaths...)
	if s.Type == "md" {
		s.Markdown, err = s.executeMarkdown(name+"/index.md", data, doc)
		if err == nil && (slices.Contains(formats, "html") || slices.Contains(formats, "pdf")) {
			s.HTML, err = markdownPage(s.Markdown)
			s.Print = s.HTML
		}
		return s, err
	}
	s.HTML, err = s.execute(name+"/index.html", data, sourcePath, doc)
	if err != nil || !slices.Contains(formats, "pdf") {
		return s, err
	}
	return s.preparePrint(name, sourcePath, doc)
}

// Prepare renders the screen and print versions of a publication.
func Prepare(name, directory, sourcePath string, doc map[string]any) (Snapshot, error) {
	return Snapshot{}.prepare(name, directory, sourcePath, doc, nil, true)
}

func (s Snapshot) preparePrint(name, sourcePath string, doc map[string]any) (Snapshot, error) {
	s.Print = s.HTML
	if s.TemplatePath != "" {
		path := filepath.Join(filepath.Dir(s.TemplatePath), "print.html")
		s.Dependencies = append(s.Dependencies, path)
		data, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			return s, nil
		}
		if err != nil {
			return Snapshot{}, err
		}
		s.LocalFiles = append(s.LocalFiles, path)
		s.Print, err = s.execute(name+"/print.html", data, sourcePath, doc)
		if err != nil {
			return Snapshot{}, err
		}
	}
	return s, nil
}

func roots(directory string) []string {
	roots := []string{directory}
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots, filepath.Join(home, ".myresume", "templates"))
	}
	return roots
}

func validName(name string) bool {
	return filepath.IsLocal(name) && name != "." && !strings.ContainsAny(name, "/\\:") &&
		strings.TrimSpace(name) == name && strings.IndexFunc(name, unicode.IsControl) < 0
}

// ComponentFiles lists matching components in filename order for a local template.
func ComponentFiles(indexPath string) ([]string, error) {
	if indexPath == "" {
		return nil, nil
	}
	dir := filepath.Join(filepath.Dir(indexPath), "components")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), filepath.Ext(indexPath)) {
			paths = append(paths, filepath.Join(dir, entry.Name()))
		}
	}
	return paths, nil
}

func (s *Snapshot) execute(name string, data []byte, sourcePath string, doc map[string]any) ([]byte, error) {
	t, err := template.New(name).Funcs(s.helpers(sourcePath)).Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("template %s: invalid syntax", name)
	}
	for _, path := range s.ComponentPaths {
		body, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if _, err := t.New(filepath.Base(path)).Parse(string(body)); err != nil {
			return nil, fmt.Errorf("template %s: invalid syntax", path)
		}
	}
	var page bytes.Buffer
	// Execution errors can contain values from the CV.
	if err = t.Execute(&page, doc); err != nil {
		if css, ok := errors.AsType[*stylesheetError](err); ok {
			return nil, fmt.Errorf("template %s: %w", name, css.error)
		}
		return nil, fmt.Errorf("template %s: rendering failed", name)
	}
	return page.Bytes(), nil
}
