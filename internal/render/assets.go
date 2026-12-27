package render

import (
	"encoding/base64"
	"errors"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (s *Snapshot) helpers(source string) template.FuncMap {
	return template.FuncMap{
		"image": func(name string) (template.URL, error) { return s.embedFile(source, name, false) },
		"asset": func(name string) (template.URL, error) { return s.embedFile(s.TemplatePath, name, false) },
		"style": func(name string) (template.URL, error) { return s.embedFile(s.TemplatePath, name, true) },
	}
}

func (s *Snapshot) embedFile(origin, name string, css bool) (template.URL, error) {
	// Ignore remote image URLs. Never retrieve network paths, including UNC names.
	if strings.HasPrefix(strings.ReplaceAll(name, "\\", "/"), "//") || strings.Contains(name, ":") && !filepath.IsAbs(name) {
		return "", nil
	}
	path := name
	if !filepath.IsAbs(name) {
		path = filepath.Join(filepath.Dir(origin), name)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("expected a regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	kind := http.DetectContentType(data)
	if css {
		if !strings.EqualFold(filepath.Ext(path), ".css") {
			return "", errors.New("expected a stylesheet")
		}
		kind = "text/css"
	} else {
		switch kind {
		case "image/png", "image/jpeg", "image/gif", "image/webp":
		default:
			return "", errors.New("expected a raster image")
		}
	}
	s.Dependencies = append(s.Dependencies, path)
	// The media type is allowlisted and the payload contains only base64.
	return template.URL("data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data)), nil
}
