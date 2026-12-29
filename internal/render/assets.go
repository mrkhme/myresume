package render

import (
	"encoding/base64"
	"errors"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (s *Snapshot) helpers(source string) template.FuncMap {
	return template.FuncMap{
		"markdown": markdown,
		"image":    func(name string) (template.URL, error) { return s.embedImage(source, name) },
		"asset":    func(name string) (template.URL, error) { return s.embedImage(s.TemplatePath, name) },
		"style":    s.stylesheet,
	}
}

func (s *Snapshot) embedImage(origin, name string) (template.URL, error) {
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
	if assetExtensions[kind] == "" || !strings.HasPrefix(kind, "image/") {
		return "", errors.New("expected a raster image")
	}
	return s.assetURL(path, kind, data), nil
}

func (s *Snapshot) assetURL(path, kind string, data []byte) template.URL {
	s.Dependencies = append(s.Dependencies, path)
	// Any helper can receive a filename from a private CV field.
	s.EmbeddedFiles++
	if s.Assets != nil {
		rel := "assets/" + strconv.Itoa(len(s.Assets)+1) + assetExtensions[kind]
		s.Assets[rel] = data
		return template.URL(rel)
	}
	// The media type is allowlisted and the payload contains only base64.
	return template.URL("data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data))
}

var assetExtensions = map[string]string{
	"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp", "text/css": ".css",
	"font/woff2": ".woff2", "font/woff": ".woff", "font/ttf": ".ttf", "font/otf": ".otf",
}
