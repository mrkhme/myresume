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
	{"modern", "html", "1.0.0", "builtin"},
	{"modern-md", "md", "1.0.0", "builtin"},
}

// Inspect both entry points before selecting a template, even when the first exists.
func entryPoint(dir string) (kind, path string, err error) {
	for _, ext := range []string{"html", "md"} {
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
		if path != "" {
			return "", "", fmt.Errorf("%s: found both index.html and index.md", dir)
		}
		kind, path = ext, p
	}
	return kind, path, nil
}

func (s *Snapshot) lookup(name, directory string) ([]byte, error) {
	if !validName(name) {
		return nil, fmt.Errorf("invalid template name %q", name)
	}
	for i, root := range roots(directory) {
		dir := filepath.Join(root, name)
		s.Dependencies = append(s.Dependencies, filepath.Join(dir, "index.html"), filepath.Join(dir, "index.md"))
		kind, path, err := entryPoint(dir)
		if err != nil {
			return nil, err
		}
		if path != "" {
			s.Type, s.TemplatePath = kind, path
			s.TemplateSource = localSource(i)
			s.LocalFiles = append(s.LocalFiles, path)
			return os.ReadFile(path)
		}
	}
	if b, ok := builtin(name); ok {
		s.Type = b.Type
		s.TemplateSource = b.Source
		return templateIndex(b.Name, b.Type, true, nil)
	}
	return nil, fmt.Errorf("template %q not found", name)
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
