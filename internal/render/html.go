// Package render turns a validated CV into an HTML document.
package render

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
)

//go:embed modern/index.html
var modern []byte

// HTML returns a full page and the file used, or an empty path for modern.
func HTML(name, directory string, doc map[string]any) ([]byte, string, error) {
	data, path, err := lookup(name, directory)
	if err != nil {
		return nil, "", err
	}
	page, err := execute(name+"/index.html", data, doc)
	return page, path, err
}

func lookup(name, directory string) ([]byte, string, error) {
	if !filepath.IsLocal(name) || name == "." || strings.ContainsAny(name, "/\\:") || strings.TrimSpace(name) != name {
		return nil, "", fmt.Errorf("invalid template name %q", name)
	}
	roots := []string{directory}
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots, filepath.Join(home, ".myresume", "templates"))
	}
	for _, root := range roots {
		path := filepath.Join(root, name, "index.html")
		data, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		return data, path, err
	}
	if name == "modern" {
		return modern, "", nil
	}
	return nil, "", fmt.Errorf("template %q not found", name)
}

func execute(name string, data []byte, doc map[string]any) ([]byte, error) {
	t, err := template.New(name).Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("template %s: invalid syntax", name)
	}
	var page bytes.Buffer
	// Execution errors can contain values from the CV.
	if err = t.Execute(&page, doc); err != nil {
		return nil, fmt.Errorf("template %s: rendering failed", name)
	}
	return page.Bytes(), nil
}
