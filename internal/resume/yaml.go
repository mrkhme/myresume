package resume

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v4"
)

func readYAML(data []byte) (any, error) {
	var docs []yaml.Node
	if err := yaml.Load(data, &docs, yaml.WithAllDocuments()); err != nil {
		// The library's error text can contain the entire source line.
		if e, ok := errors.AsType[*yaml.LoadError](err); ok && e.Mark.Line > 0 {
			return nil, fmt.Errorf("invalid YAML at line %d, column %d", e.Mark.Line, e.Mark.Column)
		}
		return nil, errors.New("invalid YAML syntax")
	}
	if len(docs) != 1 || len(docs[0].Content) != 1 {
		return nil, errors.New("expected one YAML document")
	}
	return yamlValue(docs[0].Content[0])
}

func yamlValue(n *yaml.Node) (any, error) {
	switch n.Kind {
	case yaml.MappingNode:
		out := make(map[string]any, len(n.Content)/2)
		for i := 0; i < len(n.Content); i += 2 {
			key := n.Content[i]
			if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" {
				return nil, fmt.Errorf("YAML line %d: expected a text key", key.Line)
			}
			if _, exists := out[key.Value]; exists {
				return nil, fmt.Errorf("YAML line %d: duplicate key", key.Line)
			}
			v, err := yamlValue(n.Content[i+1])
			if err != nil {
				return nil, err
			}
			out[key.Value] = v
		}
		return out, nil
	case yaml.SequenceNode:
		out := make([]any, len(n.Content))
		for i, child := range n.Content {
			v, err := yamlValue(child)
			if err != nil {
				return nil, err
			}
			out[i] = v
		}
		return out, nil
	case yaml.ScalarNode:
		switch n.ShortTag() {
		case "!!str", "!!timestamp":
			return n.Value, nil
		case "!!null":
			return nil, nil
		case "!!bool":
			switch strings.ToLower(n.Value) {
			case "true":
				return true, nil
			case "false":
				return false, nil
			}
		case "!!int", "!!float":
			// Keep the decimal spelling rather than rounding through float64.
			s := strings.TrimPrefix(strings.ReplaceAll(n.Value, "_", ""), "+")
			if len(s) > 0 && (s[0] == '-' || s[0] >= '0' && s[0] <= '9') && json.Valid([]byte(s)) {
				return json.Number(s), nil
			}
		}
	}
	return nil, fmt.Errorf("YAML line %d: expected a JSON-compatible value", n.Line)
}
