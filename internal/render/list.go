package render

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

type Info struct{ Name, Type, Version, Source string }

var builtins = []Info{
	{"ascii", "txt", "1.0.0", "builtin"},
	{"classic-docx", "docx", "1.0.0", "builtin"},
	{"modern", "html", "1.0.0", "builtin"},
	{"modern-docx", "docx", "1.0.0", "builtin"},
	{"modern-md", "md", "1.0.0", "builtin"},
	{"unicode", "txt", "1.0.0", "builtin"},
}

var entryTypes = []string{"html", "md", "docx"}

// Inspect all entry points before selecting a template.
func entryPoint(dir string) (kind, path string, err error) {
	var found []string
	for _, ext := range entryTypes {
		p := filepath.Join(dir, "index."+ext)
		info, err := os.Lstat(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			info, err = os.Stat(p)
			if err != nil {
				return "", "", err
			}
		}
		if !info.Mode().IsRegular() {
			return "", "", fmt.Errorf("%s: expected a regular file", p)
		}
		found = append(found, filepath.Base(p))
		kind, path = ext, p
	}
	if len(found) > 1 {
		return "", "", fmt.Errorf("%s: multiple entry points: %s", dir, strings.Join(found, ", "))
	}
	return kind, path, nil
}

// TemplateType resolves local overrides before planning automatic outputs.
func TemplateType(name, directory string) (string, error) {
	var s Snapshot
	err := s.resolve(name, directory)
	return s.Type, err
}

func (s *Snapshot) resolve(name, directory string) error {
	if !validName(name) {
		return fmt.Errorf("invalid template name %q", name)
	}
	for i, root := range roots(directory) {
		dir := filepath.Join(root, name)
		for _, kind := range entryTypes {
			s.Dependencies = append(s.Dependencies, filepath.Join(dir, "index."+kind))
		}
		kind, path, err := entryPoint(dir)
		if err != nil {
			return err
		}
		if path != "" {
			s.Type, s.TemplatePath = kind, path
			s.TemplateSource = localSource(i)
			s.LocalFiles = append(s.LocalFiles, path)
			return nil
		}
	}
	if b, ok := builtin(name); ok {
		s.Type = b.Type
		s.TemplateSource = b.Source
		return nil
	}
	return fmt.Errorf("template %q not found", name)
}

func (s *Snapshot) lookup(name, directory string) ([]byte, error) {
	if err := s.resolve(name, directory); err != nil || s.Type == "txt" {
		return nil, err
	}
	if s.TemplatePath == "" {
		return templateIndex(name, s.Type, true, nil)
	}
	if s.Type == "docx" {
		data, err := readWordFile(s.TemplatePath)
		if err != nil {
			return nil, fmt.Errorf("template %q: %w", name, err)
		}
		return data, nil
	}
	return os.ReadFile(s.TemplatePath)
}

func builtin(name string) (Info, bool) {
	for _, b := range builtins {
		if b.Name == name {
			return b, true
		}
	}
	return Info{}, false
}

func localSource(i int) string {
	if i == 0 {
		return "workspace"
	}
	return "user"
}

// List returns effective templates in name order without executing them.
func List(directory string) ([]Info, error) {
	var list []Info
	seen := map[string]bool{}
	for i, root := range roots(directory) {
		entries, err := os.ReadDir(root)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			name := entry.Name()
			if seen[name] || !validName(name) || (!entry.IsDir() && entry.Type()&os.ModeSymlink == 0) {
				continue
			}
			dir := filepath.Join(root, name)
			kind, _, err := entryPoint(dir)
			if err != nil {
				return nil, err
			}
			if kind == "" {
				continue
			}
			version := "-"
			data, err := os.ReadFile(filepath.Join(dir, "VERSION"))
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return nil, err
			}
			if v := strings.TrimSpace(string(data)); v != "" {
				if strings.IndexFunc(v, unicode.IsControl) >= 0 {
					return nil, fmt.Errorf("%s: expected one version line", dir)
				}
				version = v
			}
			seen[name] = true
			list = append(list, Info{name, kind, version, localSource(i)})
		}
	}
	for _, b := range builtins {
		if !seen[b.Name] {
			list = append(list, b)
		}
	}
	slices.SortFunc(list, func(a, b Info) int { return strings.Compare(a.Name, b.Name) })
	return list, nil
}
