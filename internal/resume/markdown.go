package resume

import (
	"bytes"
	"errors"
	"unicode/utf8"
)

func readMarkdown(data []byte) (any, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("expected UTF-8 Markdown")
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	doc := make(map[string]any)
	first, rest, _ := bytes.Cut(data, []byte("\n"))
	if string(bytes.TrimSuffix(first, []byte("\r"))) == "---" {
		for {
			if len(rest) == 0 {
				return nil, errors.New("missing closing --- for YAML header")
			}
			line, after, _ := bytes.Cut(rest, []byte("\n"))
			if string(bytes.TrimSuffix(line, []byte("\r"))) == "---" {
				header, err := readYAML(data[:len(data)-len(rest)])
				if err != nil {
					return nil, err
				}
				var ok bool
				doc, ok = header.(map[string]any)
				if !ok {
					return nil, errors.New("expected a CV object in YAML header")
				}
				data = after
				break
			}
			rest = after
		}
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("expected a Markdown body")
	}
	if _, exists := doc["basics"]; !exists {
		doc["basics"] = map[string]any{}
	}
	basics, ok := doc["basics"].(map[string]any)
	if !ok {
		return nil, errors.New("expected an object at basics")
	}
	if _, exists := basics["summary"]; exists {
		return nil, errors.New("basics.summary conflicts with Markdown body")
	}
	basics["summary"] = string(data)
	return doc, nil
}
