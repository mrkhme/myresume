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

type Info struct{ Name, Version, Source string }

// List returns effective templates in name order without executing them.
func List(directory string) ([]Info, error) {
	var list []Info
	seen := map[string]bool{}
	for i, root := range roots(directory) {
		source := "workspace"
		if i > 0 {
			source = "user"
		}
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
			path := filepath.Join(dir, "index.html")
			info, err := os.Stat(path)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("%s: expected a regular file", path)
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
			list = append(list, Info{name, version, source})
		}
	}
	if !seen["modern"] {
		list = append(list, Info{"modern", "1.0.0", "builtin"})
	}
	slices.SortFunc(list, func(a, b Info) int { return strings.Compare(a.Name, b.Name) })
	return list, nil
}
