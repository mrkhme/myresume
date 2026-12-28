package render

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"text/template"
)

const maxSteps = 100000

// Store structural offsets so untouched XML keeps its original prefixes and styles.
type wordNode struct {
	kind          string
	start, end    int
	children      []*wordNode
	text          string
	fields        []wordField
	action, field string
	close         int
}
type wordField struct {
	from, to int
	path     string
}

var wordPath = regexp.MustCompile(`^(?:\.|(?:\.[\pL_][\pL_0-9]*)+)$`)

func parseWord(data []byte) (*wordNode, error) {
	root := &wordNode{end: len(data)}
	stack := []*wordNode{root}
	d := xml.NewDecoder(bytes.NewReader(data))
	depth, count := 0, 0
	var fragment strings.Builder
	for {
		pos := int(d.InputOffset())
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("invalid XML at byte %d", pos)
		}
		n := stack[len(stack)-1]
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if n.kind == "t" {
				return nil, fmt.Errorf("nested element in Word text at byte %d", pos)
			}
			if depth == 1 && t.Name != (xml.Name{Space: wordNS, Local: "document"}) {
				return nil, errors.New("invalid Word document")
			}
			if t.Name.Space != wordNS {
				continue
			}
			k := t.Name.Local
			switch k {
			case "body", "p", "tbl", "tr", "tc", "t":
				count++
				if count > maxSteps {
					return nil, errors.New("too many Word elements")
				}
				if k == "body" && depth != 2 ||
					(k == "p" || k == "tbl") && n.kind != "body" && n.kind != "tc" ||
					k == "t" && n.kind != "p" || k == "tr" && n.kind != "tbl" || k == "tc" && n.kind != "tr" {
					return nil, fmt.Errorf("unsupported Word structure at byte %d", pos)
				}
				child := &wordNode{kind: k, start: pos}
				n.children = append(n.children, child)
				stack = append(stack, child)
			}
		case xml.CharData:
			if n.kind == "t" {
				fragment.Write(t)
			}
		case xml.EndElement:
			depth--
			if t.Name.Space == wordNS && t.Name.Local == n.kind {
				n.end = int(d.InputOffset())
				stack = stack[:len(stack)-1]
				if n.kind == "t" {
					n.text = fragment.String()
					fragment.Reset()
				} else if n.kind == "p" {
					if err := n.parseParagraph(); err != nil {
						return nil, fmt.Errorf("paragraph at byte %d: %w", n.start, err)
					}
				}
			}
		}
	}
	if len(root.children) != 1 || root.children[0].kind != "body" {
		return nil, errors.New("missing Word body")
	}
	return root, root.linkBlocks()
}

// Match over the whole paragraph, then attach the substitution to its first run.
func (n *wordNode) parseParagraph() error {
	var b strings.Builder
	for _, run := range n.children {
		b.WriteString(run.text)
	}
	text := b.String()
	n.text = text
	run, offset, markers := 0, 0, 0
	for pos := 0; pos < len(text); {
		start := strings.Index(text[pos:], "{{")
		if start < 0 {
			start = len(text) - pos
		}
		start += pos
		if strings.Contains(text[pos:start], "}}") {
			return errors.New("unmatched closing braces")
		}
		if start == len(text) {
			break
		}
		markers++
		if markers > maxSteps {
			return errors.New("too many placeholders")
		}
		stop := strings.Index(text[start+2:], "}}")
		if stop < 0 {
			return errors.New("unclosed placeholder")
		}
		stop += start + 4
		expr := strings.TrimSpace(text[start+2 : stop-2])
		if !wordPath.MatchString(expr) {
			parts := strings.Fields(expr)
			if strings.TrimSpace(text) != text[start:stop] {
				return errors.New("block boundary must occupy its own paragraph")
			}
			if expr == "end" {
				n.action = "end"
				return nil
			}
			if len(parts) != 2 || (parts[0] != "range" && parts[0] != "if" && parts[0] != "with") || !wordPath.MatchString(parts[1]) {
				return errors.New("unsupported template expression")
			}
			n.action, n.field = parts[0], parts[1]
			return nil
		}
		for offset < stop {
			r := n.children[run]
			next := offset + len(r.text)
			if start < next {
				r.fields = append(r.fields, wordField{max(0, start-offset), min(stop-offset, len(r.text)), expr})
				expr = ""
			}
			if next > stop {
				break
			}
			run++
			offset = next
		}
		pos = stop
	}
	return nil
}

func (n *wordNode) linkBlocks() error {
	// A marker in a dedicated first cell controls entire rows of the same table.
	if n.kind == "tr" && len(n.children) > 0 && len(n.children[0].children) == 1 {
		first := n.children[0].children[0]
		if first.action != "" {
			for _, cell := range n.children[1:] {
				for _, p := range cell.children {
					if p.kind != "p" || strings.TrimSpace(p.text) != "" {
						return fmt.Errorf("non-empty boundary row at byte %d", n.start)
					}
				}
			}
			n.action, n.field = first.action, first.field
			return nil
		}
	}
	var open []int
	for i, c := range n.children {
		if err := c.linkBlocks(); err != nil {
			return err
		}
		switch c.action {
		case "":
		case "end":
			if len(open) == 0 {
				return fmt.Errorf("unexpected end at byte %d", c.start)
			}
			start := open[len(open)-1]
			n.children[start].close = i - start
			open = open[:len(open)-1]
		default:
			open = append(open, i)
			if len(open) > maxDepth {
				return errors.New("too many nested blocks")
			}
		}
	}
	if len(open) > 0 {
		return fmt.Errorf("missing end for block at byte %d", n.children[open[0]].start)
	}
	return nil
}

func wordValue(v any, field string) any {
	if field == "." {
		return v
	}
	for key := range strings.SplitSeq(field[1:], ".") {
		m, _ := v.(map[string]any)
		v = m[key]
		if v == nil {
			break
		}
	}
	return v
}

type wordWriter struct {
	bytes.Buffer
	source []byte
	steps  int
}

func fillWord(data []byte, doc map[string]any) ([]byte, error) {
	root, err := parseWord(data)
	if err != nil {
		return nil, err
	}
	w := wordWriter{source: data}
	if err = w.nodes(root.children, root.start, root.end, doc); err != nil {
		return nil, err
	}
	return w.Bytes(), nil
}

func (w *wordWriter) raw(start, end int) error {
	if end-start > maxExpanded-w.Len() {
		return errors.New("DOCX output too large")
	}
	w.Write(w.source[start:end])
	return nil
}

func (w *wordWriter) nodes(nodes []*wordNode, start, end int, ctx any) error {
	w.steps++
	if w.steps > maxSteps {
		return errors.New("DOCX expansion limit exceeded")
	}
	for i := 0; i < len(nodes); i++ {
		n := nodes[i]
		if err := w.raw(start, n.start); err != nil {
			return err
		}
		start = n.end
		if n.action == "" {
			if len(n.fields) > 0 {
				if err := w.replace(n, ctx); err != nil {
					return fmt.Errorf("text at byte %d: %w", n.start, err)
				}
			} else if err := w.nodes(n.children, n.start, n.end, ctx); err != nil {
				return err
			}
			continue
		}
		close := nodes[i+n.close]
		body := nodes[i+1 : i+n.close]
		v := wordValue(ctx, n.field)
		if n.action == "range" {
			items, ok := v.([]any)
			if !ok && v != nil {
				return fmt.Errorf("range at byte %d requires a list", n.start)
			}
			for _, item := range items {
				if err := w.nodes(body, n.end, close.start, item); err != nil {
					return err
				}
			}
		} else if truth, _ := template.IsTrue(v); truth && v != json.Number("0") {
			if n.action == "if" {
				v = ctx
			}
			if err := w.nodes(body, n.end, close.start, v); err != nil {
				return err
			}
		}
		i += n.close
		start = close.end
	}
	return w.raw(start, end)
}

func (w *wordWriter) replace(n *wordNode, ctx any) error {
	w.steps += len(n.fields)
	if w.steps > maxSteps {
		return errors.New("DOCX expansion limit exceeded")
	}
	var b strings.Builder
	pos := 0
	for _, field := range n.fields {
		b.WriteString(n.text[pos:field.from])
		pos = field.to
		if field.path == "" {
			continue
		}
		v := wordValue(ctx, field.path)
		switch x := v.(type) {
		case nil:
		case string, json.Number, bool, int, float64:
			s := fmt.Sprint(x)
			if len(s) > maxExpanded-b.Len() {
				return errors.New("DOCX text too large")
			}
			b.WriteString(s)
		default:
			return errors.New("cannot print an object or list")
		}
	}
	b.WriteString(n.text[pos:])
	text := strings.ReplaceAll(strings.ReplaceAll(b.String(), "\r\n", "\n"), "\r", "\n")
	first := true
	for line := range strings.SplitSeq(text, "\n") {
		if len(line) > maxExpanded-w.Len() {
			return errors.New("DOCX text too large")
		}
		if !first {
			w.WriteString(`<w:br xmlns:w="` + wordNS + `"/>`)
		}
		first = false
		w.WriteString(`<w:t xmlns:w="` + wordNS + `" xml:space="preserve">`)
		if err := xml.EscapeText(w, []byte(line)); err != nil {
			return err
		}
		w.WriteString("</w:t>")
		if w.Len() > maxExpanded {
			return errors.New("DOCX text too large")
		}
	}
	return nil
}

func (w *wordWriter) Write(data []byte) (int, error) {
	if len(data) > maxExpanded-w.Len() {
		return 0, errors.New("DOCX text too large")
	}
	return w.Buffer.Write(data)
}
