package render

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
	"unicode/utf8"
)

// Keep CommonMark in profile text, including autolinks, but show HTML as text.
var htmlStart = regexp.MustCompile(`<([a-zA-Z][a-zA-Z0-9-]*[\s/>]|[!/?])`)

var markdownFuncs = template.FuncMap{
	"literal": markdownLiteral,
	"profile": func(s string) string { return htmlStart.ReplaceAllString(s, "&lt;$1") },
}

// Literal fields are single lines, even when used inside a heading or list.
func markdownLiteral(s string) string {
	var out strings.Builder
	digits := true
	for i, r := range strings.Join(strings.Fields(s), " ") {
		// Avoid starting an ordered list with e.g. "1. Example".
		if strings.ContainsRune("\\`*_[]<>#&~", r) ||
			(i == 0 && strings.ContainsRune("-+=", r)) ||
			(i > 0 && digits && (r == '.' || r == ')')) {
			out.WriteByte('\\')
		}
		out.WriteRune(r)
		digits = digits && r >= '0' && r <= '9'
	}
	return out.String()
}

func (s *Snapshot) executeMarkdown(name string, data []byte, doc map[string]any) ([]byte, error) {
	t := template.New(name).Funcs(markdownFuncs)
	parse := func(t *template.Template, path string, body []byte) error {
		if !utf8.Valid(body) {
			return fmt.Errorf("template %s: expected UTF-8", path)
		}
		if _, err := t.Parse(string(body)); err != nil {
			return fmt.Errorf("template %s: invalid syntax", path)
		}
		return nil
	}
	if err := parse(t, name, data); err != nil {
		return nil, err
	}
	for _, path := range s.ComponentPaths {
		body, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if err := parse(t.New(filepath.Base(path)), path, body); err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	// Template errors can include private CV fields. Even a UTF-8 template
	// can produce invalid bytes, for instance by slicing a string.
	if err := t.Execute(&out, doc); err != nil || !utf8.Valid(out.Bytes()) {
		return nil, fmt.Errorf("template %s: rendering failed", name)
	}
	return out.Bytes(), nil
}
