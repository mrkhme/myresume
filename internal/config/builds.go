package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

type Build struct {
	Name     string
	Template string
	Formats  []string `yaml:"formats,flow"`
	Filename string   `yaml:"filename,omitempty"`
}

func (b Build) Stem(source string) string {
	if b.Filename != "" {
		return b.Filename
	}
	base := filepath.Base(source)
	return strings.TrimSuffix(base, filepath.Ext(base)) + "-" + b.Template
}

func (w *Workspace) decodeBuilds(value any) error {
	items, ok := value.([]any)
	if !ok || len(items) == 0 {
		return errors.New("builds: expected a non-empty list")
	}
	for i, item := range items {
		prefix := fmt.Sprintf("builds[%d]", i)
		fields, ok := item.(map[string]any)
		if !ok {
			return fmt.Errorf("%s: expected a mapping", prefix)
		}
		var b Build
		for key, value := range fields {
			switch key {
			case "name", "template":
			case "filename":
				if err := assign(prefix+".filename", &b.Filename, value); err != nil {
					return err
				}
			case "formats":
				list, ok := value.([]any)
				if !ok {
					return fmt.Errorf("%s.formats: expected a list", prefix)
				}
				for _, v := range list {
					s, _ := v.(string)
					b.Formats = append(b.Formats, s)
				}
			default:
				return fmt.Errorf("%s.%s: unknown field", prefix, key)
			}
		}
		b.Name, _ = fields["name"].(string)
		b.Template, _ = fields["template"].(string)
		if strings.TrimSpace(b.Name) == "" || strings.ContainsAny(b.Name, "\r\n\t") {
			return fmt.Errorf("%s.name: expected non-empty text", prefix)
		}
		if err := b.ValidateOutput(); err != nil {
			return fmt.Errorf("%s.%w", prefix, err)
		}
		if slices.ContainsFunc(w.Builds, func(other Build) bool { return other.Name == b.Name }) {
			return fmt.Errorf("%s.name: duplicate build %q", prefix, b.Name)
		}
		w.Builds = append(w.Builds, b)
	}
	return nil
}

func (b Build) ValidateOutput() error {
	if strings.TrimSpace(b.Template) != b.Template || !SafeName(b.Template) {
		return errors.New("template: expected a template name")
	}
	if b.Filename != "" && !SafeName(b.Filename) {
		return errors.New("filename: expected a safe file stem")
	}
	if len(b.Formats) == 0 {
		return errors.New("formats: expected a non-empty list")
	}
	for i, f := range b.Formats {
		switch f {
		case "html", "pdf", "md", "txt", "docx":
		default:
			return fmt.Errorf("formats[%d]: expected html, pdf, md, txt or docx", i)
		}
		if slices.Contains(b.Formats[:i], f) {
			return fmt.Errorf("formats[%d]: duplicate format %s", i, f)
		}
	}
	return nil
}

func SafeName(s string) bool {
	return filepath.IsLocal(s) && s != "." && !strings.ContainsAny(s, "/\\<>:\"|?*") &&
		!strings.HasSuffix(s, ".") && !strings.HasSuffix(s, " ") && strings.IndexFunc(s, func(r rune) bool { return r < 32 }) < 0
}
