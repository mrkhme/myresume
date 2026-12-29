// Package workspace creates the local files used by myresume.
package workspace

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v4"
)

//go:embed config.yaml
var exampleConfig []byte

//go:embed resume.yaml
var exampleCV []byte

// Result records each workspace file as created (true) or kept (false).
type Result map[string]bool

// Init creates a standalone workspace with fixed local defaults.
func Init(target string, setup func() (bool, error), preview func() (map[string][]byte, error)) (Result, error) {
	if strings.TrimSpace(target) == "" {
		return nil, errors.New("workspace path is required")
	}
	target = filepath.Clean(target)
	w := Shared{
		Config: filepath.Join(target, "config.yaml"), Templates: filepath.Join(target, "templates"),
		Source: "resume.yaml", Output: target, Stem: "resume-modern",
	}
	return initialize(target, w, false, setup, preview)
}

// Shared keeps the unmodified source name relative to the current directory.
type Shared struct {
	Config, Templates, Source, Output, Stem string
}

func (w Shared) Init(setup func() (bool, error), preview func() (map[string][]byte, error)) (Result, error) {
	if !filepath.IsLocal(w.Source) {
		return nil, fmt.Errorf("%s: expected a source inside the current directory", w.Source)
	}
	w.Source = filepath.Clean(w.Source)
	if strings.EqualFold(w.Source, "config.yaml") {
		return nil, fmt.Errorf("%s: conflicts with local configuration", w.Source)
	}
	for parent := filepath.Dir(w.Source); parent != "."; parent = filepath.Dir(parent) {
		if strings.EqualFold(parent, "config.yaml") {
			return nil, fmt.Errorf("%s: conflicts with local configuration", parent)
		}
		if _, err := check(parent, true); err != nil {
			return nil, err
		}
	}
	// A configured directory can conflict with a file even before either exists.
	source, err := filepath.Abs(w.Source)
	if err != nil {
		return nil, err
	}
	for _, path := range []string{w.Output, w.Templates} {
		dir, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		for ; filepath.Dir(dir) != dir; dir = filepath.Dir(dir) {
			if strings.EqualFold(dir, source) || strings.EqualFold(dir, w.Config) {
				return nil, fmt.Errorf("%s: expected a directory and a file", dir)
			}
		}
	}
	switch strings.ToLower(filepath.Ext(w.Source)) {
	case ".yaml", ".yml", ".json":
	default:
		return nil, fmt.Errorf("%s: expected .yaml, .yml or .json", w.Source)
	}
	return initialize(".", w, true, setup, preview)
}

func initialize(target string, w Shared, shared bool, setup func() (bool, error), preview func() (map[string][]byte, error)) (Result, error) {
	configDir := filepath.Dir(w.Config)
	for _, dir := range []string{configDir, w.Templates} {
		if _, err := check(dir, true); err != nil {
			return nil, err
		}
	}
	configExists, err := check(w.Config, false)
	if err != nil {
		return nil, err
	}
	sourceExists, err := check(filepath.Join(target, w.Source), false)
	if err != nil {
		return nil, err
	}
	fresh := preview != nil && !sourceExists && (shared || !configExists)
	result := Result{}
	if fresh {
		if _, err := check(w.Output, true); err != nil {
			return nil, err
		}
	}
	for _, ext := range []string{".html", ".pdf"} {
		path := filepath.Join(w.Output, w.Stem+ext)
		exists, err := check(path, false)
		if fresh && err != nil {
			return nil, err
		}
		if exists {
			result[label(path, shared)] = false
		}
	}
	var pdf bool
	if setup != nil {
		pdf, err = setup()
		if err != nil {
			return nil, err
		}
	}
	data := exampleConfig
	if shared {
		data, _, _ = bytes.Cut(data, []byte("# Local publications"))
	}
	if pdf {
		data = bytes.Replace(data, []byte("formats: [html]"), []byte("formats: [html, pdf]"), 1)
	}
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return nil, err
	}
	settings, err := os.OpenRoot(configDir)
	if err != nil {
		return nil, err
	}
	defer settings.Close()
	if shared {
		err = os.MkdirAll(w.Templates, 0700)
	} else {
		err = settings.MkdirAll("templates", 0700)
	}
	if err != nil {
		return nil, err
	}
	created, err := create(settings, "config.yaml", data)
	if err != nil {
		return nil, err
	}
	result[label(w.Config, shared)] = created
	fresh = fresh && (shared || created)
	root, err := os.OpenRoot(target)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if err := root.MkdirAll(filepath.Dir(w.Source), 0700); err != nil {
		return nil, err
	}
	cv := exampleCV
	if strings.EqualFold(filepath.Ext(w.Source), ".json") {
		var doc map[string]any
		if err := yaml.Load(cv, &doc); err != nil {
			return nil, err
		}
		cv, err = json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return nil, err
		}
	}
	created, err = create(root, w.Source, cv)
	if err != nil {
		return nil, err
	}
	result[w.Source] = created
	if fresh && created {
		outputs, err := preview()
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(w.Output, 0700); err != nil {
			return nil, err
		}
		out, err := os.OpenRoot(w.Output)
		if err != nil {
			return nil, err
		}
		defer out.Close()
		for name, data := range outputs {
			created, err := create(out, name, data)
			if err != nil {
				return nil, err
			}
			result[label(filepath.Join(w.Output, name), shared)] = created
		}
	}
	return result, nil
}

func label(path string, shared bool) string {
	if shared {
		return path
	}
	return filepath.Base(path)
}

func create(root *os.Root, name string, data []byte) (bool, error) {
	f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		_, err := check(filepath.Join(root.Name(), name), false)
		return false, err
	}
	if err != nil {
		return false, fmt.Errorf("%s: %w", root.Name(), err)
	}
	_, writeErr := f.Write(data)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return false, fmt.Errorf("%s: %w", root.Name(), err)
	}
	return true, nil
}

func check(path string, dir bool) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return false, fmt.Errorf("%s: refusing symbolic link", path)
	}
	if dir && !info.IsDir() {
		return false, fmt.Errorf("%s: expected a directory", path)
	}
	if !dir && !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s: expected a regular file", path)
	}
	return true, nil
}
