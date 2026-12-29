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

func markdownPage(data []byte) ([]byte, error) {
	var page bytes.Buffer
	page.WriteString(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>CV</title>
<style>
body { max-width: 46rem; margin: 3rem auto; padding: 0 5%; color: #233834; font: 16px/1.55 "Segoe UI", sans-serif; overflow-wrap: anywhere }
h1 { font: 2.8rem/1.1 Georgia, serif; margin-bottom: .4em }
h2 { color: #286959; border-top: 1px solid #d5e0dc; padding-top: .75em; margin-top: 1.5em }
h3, p, ul { margin: .5em 0 }
a { color: #286959 }
pre { white-space: pre-wrap }
@page { size: A4; margin: 15mm }
@media print {
 body { margin: 0; padding: 0; max-width: none; font-size: 10pt }
 h1, h2, h3 { break-after: avoid }
 li { break-inside: avoid }
}
</style>
</head>
<body>
<main>
`)
	if err := markdownParser.Convert(data, &page); err != nil {
		return nil, err
	}
	page.WriteString("</main>\n</body>\n</html>\n")
	return page.Bytes(), nil
}

func textPage(text []byte) []byte {
	var page bytes.Buffer
	page.WriteString(`<!doctype html>
<meta charset="utf-8">
<title>CV</title>
<style>
pre { font: 16px/1.35 Consolas, "Liberation Mono", monospace; font-variant-ligatures: none }
@page { size: A4; margin: 15mm }
@media print {
  body, pre { margin: 0 }
  pre { font-size: 10pt }
}
</style>
<pre>`)
	template.HTMLEscape(&page, text)
	page.WriteString("</pre>\n")
	return page.Bytes()
}

func fencedText(text []byte) []byte {
	longest, run := 2, 0
	for _, b := range text {
		if b == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", longest+1)
	return []byte(fence + "\n" + string(text) + fence + "\n")
}
