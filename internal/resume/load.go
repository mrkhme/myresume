// Package resume reads a CV into a JSON-compatible tree without dropping extensions.
package resume

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Load reads exactly one object, without applying schema defaults or corrections.
func Load(path string) (map[string]any, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".yaml" && ext != ".yml" && ext != ".json" {
		return nil, fmt.Errorf("%s: expected .yaml, .yml or .json", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if ext == ".json" {
		return decode(path, data, readJSON)
	}
	return DecodeYAML(path, data)
}

// DecodeYAML uses path for diagnostics without reading the source on disk.
func DecodeYAML(path string, data []byte) (map[string]any, error) {
	return decode(path, data, readYAML)
}

func decode(path string, data []byte, read func([]byte) (any, error)) (map[string]any, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("%s: empty document", path)
	}
	value, err := read(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	doc, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s: expected a CV object", path)
	}
	return doc, nil
}

func readJSON(data []byte) (any, error) {
	// Validate before decoding into maps, which would otherwise overwrite duplicates.
	scan := jsontext.NewDecoder(bytes.NewReader(data))
	if err := scan.SkipValue(); err != nil {
		offset := scan.InputOffset()
		if syn, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
			offset = syn.ByteOffset
		}
		reason := "invalid syntax"
		if errors.Is(err, jsontext.ErrDuplicateName) {
			reason = "duplicate key"
		}
		return nil, fmt.Errorf("JSON at byte %d: %s", offset+1, reason)
	}
	if _, err := scan.ReadToken(); err != io.EOF {
		return nil, fmt.Errorf("unexpected content after JSON object at byte %d", scan.InputOffset()+1)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, errors.New("invalid JSON document")
	}
	return v, nil
}
