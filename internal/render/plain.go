package render

import (
	"bytes"
	"html"
	"regexp"
	"strings"
	"unicode"

	"github.com/rivo/uniseg"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

var terminalEscape = regexp.MustCompile("(?:\x1b\\[|\u009b)[0-?]*[ -/]*[@-~]|(?:\x1b\\]|\u009d)[^\x07\x1b\u009c]*(?:\x07|\x1b\\\\|\u009c)")

func visibleText(s string) string {
	s = terminalEscape.ReplaceAllString(s, "")
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return ' '
		}
		return r
	}, s)), " ")
}

func plainProfile(s string) string {
	source := []byte(s)
	root := markdownParser.Parser().Parse(text.NewReader(source))
	var b strings.Builder
	ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			if link, ok := node.(*ast.Link); ok {
				b.WriteString(" (" + html.UnescapeString(string(link.Destination)) + ")")
			} else if node.Type() == ast.TypeBlock {
				b.WriteByte(' ')
			}
			return ast.WalkContinue, nil
		}
		switch n := node.(type) {
		case *ast.Image:
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			b.WriteString(html.UnescapeString(string(n.Value(source))))
			if n.SoftLineBreak() || n.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.AutoLink:
			b.Write(n.Label(source))
		case *ast.RawHTML:
			b.Write(n.Segments.Value(source))
		case *ast.CodeBlock, *ast.FencedCodeBlock, *ast.HTMLBlock:
			b.Write(node.Lines().Value(source))
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

func plainFields(entry map[string]any, keys string) []string {
	var lines []string
	for key := range strings.FieldsSeq(keys) {
		var s string
		switch v := entry[key].(type) {
		case string:
			s = v
			if key == "summary" {
				s = plainProfile(terminalEscape.ReplaceAllString(s, ""))
			}
		case map[string]any:
			if key == "location" {
				s = strings.Join(plainFields(v, "city region countryCode"), ", ")
			}
		case []any:
			var values []string
			for _, item := range v {
				value, _ := item.(string)
				if skill, ok := item.(map[string]any); ok && key == "skills" {
					value = strings.Join(plainFields(skill, "name level keywords"), ", ")
				}
				if value = visibleText(value); value != "" {
					if key == "highlights" {
						lines = append(lines, "- "+value)
					} else {
						values = append(values, value)
					}
				}
			}
			s = strings.Join(values, ", ")
		case bool:
			if key == "availableOnRequest" && v {
				s = "Available on request"
			}
		}
		if s = visibleText(s); s != "" {
			lines = append(lines, s)
		}
	}
	return lines
}

func plainWrap(lines []string, width int) []string {
	var result []string
	for _, line := range lines {
		prefix, indent := "", ""
		if strings.HasPrefix(line, "- ") {
			prefix, indent, line = "- ", "  ", line[2:]
		}
		var current strings.Builder
		current.WriteString(prefix)
		used := len(prefix)
		flush := func() {
			result = append(result, current.String())
			current.Reset()
			current.WriteString(indent)
			used = len(indent)
		}
		for word := range strings.FieldsSeq(line) {
			if used > len(indent) {
				if used+1+uniseg.StringWidth(word) > width {
					flush()
				} else {
					current.WriteByte(' ')
					used++
				}
			}
			clusters := uniseg.NewGraphemes(word)
			for clusters.Next() {
				if used+clusters.Width() > width {
					flush()
				}
				current.WriteString(clusters.Str())
				used += clusters.Width()
			}
		}
		flush()
	}
	return result
}

func plainText(name string, doc map[string]any) []byte {
	const left, right = 20, 53
	top, bottom, bar := "+-++", "+-++", "|"
	if name == "unicode" {
		top, bottom, bar = "┌─┬┐", "└─┴┘", "│"
	}
	var out bytes.Buffer
	border := func(symbols string) {
		r := []rune(symbols)
		out.WriteString(string(r[0]) + strings.Repeat(string(r[1]), left+2) + string(r[2]) + strings.Repeat(string(r[1]), right+2) + string(r[3]) + "\n")
	}
	cell := func(lines []string, i, width int) string {
		var s string
		if i < len(lines) {
			s = lines[i]
		}
		return " " + s + strings.Repeat(" ", width-uniseg.StringWidth(s)+1)
	}
	basics, _ := doc["basics"].(map[string]any)
	profiles, _ := basics["profiles"].([]any)
	rows := func(key string) []any {
		items, _ := doc[key].([]any)
		return items
	}
	for _, section := range []struct {
		title          string
		items          []any
		label, details string
	}{
		{"CV", []any{basics}, "name", "label email phone url location"},
		{"Profiles", profiles, "network", "username url"},
		{"Profile", []any{basics}, "", "summary"},
		{"Objective", []any{doc}, "", "objective"},
		{"Experience", rows("work"), "position startDate endDate", "name location url description summary highlights keywords skills"},
		{"Volunteering", rows("volunteer"), "position startDate endDate", "organization location url summary highlights skills"},
		{"Education", rows("education"), "studyType startDate endDate", "area institution location url score summary courses skills"},
		{"Awards", rows("awards"), "title date", "awarder summary"},
		{"Certificates", rows("certificates"), "name date", "issuer url summary"},
		{"Publications", rows("publications"), "name releaseDate", "authors publisher url summary"},
		{"Skills", rows("skills"), "name", "level keywords"},
		{"Languages", rows("languages"), "language", "fluency"},
		{"Interests", rows("interests"), "name", "keywords"},
		{"References", rows("references"), "name", "organization reference availableOnRequest"},
		{"Projects", rows("projects"), "name startDate endDate", "entity roles url description summary highlights keywords skills"},
	} {
		started := false
		for _, item := range section.items {
			entry, _ := item.(map[string]any)
			a := plainWrap(plainFields(entry, section.label), left)
			b := plainWrap(plainFields(entry, section.details), right)
			if len(a)+len(b) == 0 {
				continue
			}
			if !started {
				if out.Len() > 0 {
					out.WriteByte('\n')
				}
				out.WriteString(strings.ToUpper(section.title) + "\n")
				border(top)
				started = true
			}
			for i := range max(len(a), len(b)) {
				out.WriteString(bar + cell(a, i, left) + bar + cell(b, i, right) + bar + "\n")
			}
		}
		if started {
			border(bottom)
		}
	}
	if out.Len() == 0 {
		out.WriteByte('\n')
	}
	return out.Bytes()
}
