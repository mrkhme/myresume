package render

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// ReadCSSFile applies the same template boundary during rendering and polling.
func ReadCSSFile(templatePath, path string) ([]byte, error) {
	dir := filepath.Dir(templatePath)
	rel, err := filepath.Rel(dir, path)
	if err != nil || !filepath.IsLocal(rel) {
		return nil, fmt.Errorf("%s: outside template directory", path)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Stat(rel)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: expected a regular file", rel)
	}
	return root.ReadFile(rel)
}

func (s *Snapshot) readCSS(path string) ([]byte, error) {
	data, err := ReadCSSFile(s.TemplatePath, path)
	if err != nil {
		return nil, err
	}
	if s.CSSFiles == nil {
		s.CSSFiles = make(map[string][sha256.Size]byte)
	}
	s.CSSFiles[path] = sha256.Sum256(data)
	return data, nil
}

type stylesheetError struct{ error }

func (s *Snapshot) stylesheet(name string) (template.URL, error) {
	if !filepath.IsLocal(name) || strings.Contains(name, ":") || strings.HasPrefix(name, "\\") || !strings.EqualFold(filepath.Ext(name), ".css") {
		return "", fmt.Errorf("%s: expected a local stylesheet", name)
	}
	path := filepath.Join(filepath.Dir(s.TemplatePath), name)
	data, err := s.readCSS(path)
	if err != nil {
		return "", err
	}
	data, err = rewriteCSS(data, func(raw string) (string, error) {
		lower := strings.ToLower(raw)
		file, err := url.PathUnescape(raw)
		if err != nil || file == "" || strings.Contains(lower, "%2f") || strings.HasPrefix(file, "/") ||
			strings.ContainsAny(file, "\\:?#") || strings.ContainsFunc(file, unicode.IsControl) {
			return "", errors.New("expected a relative CSS URL")
		}
		asset := filepath.Join(filepath.Dir(path), filepath.FromSlash(file))
		content, err := s.readCSS(asset)
		if err != nil {
			return "", err
		}
		kind := http.DetectContentType(content)
		ext := strings.ToLower(filepath.Ext(asset))
		if ext == ".jpeg" {
			ext = ".jpg"
		}
		if assetExtensions[kind] == "" || assetExtensions[kind] != ext {
			return "", fmt.Errorf("%s: expected a supported raster image or font matching its extension", file)
		}
		ref := s.assetURL(asset, kind, content)
		return strings.TrimPrefix(string(ref), "assets/"), nil
	})
	if err != nil {
		return "", &stylesheetError{fmt.Errorf("stylesheet %q: %w", name, err)}
	}
	return s.assetURL(path, "text/css", data), nil
}
