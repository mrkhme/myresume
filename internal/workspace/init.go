// Package workspace creates the local files used by myresume.
package workspace

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed config.yaml
var exampleConfig []byte

//go:embed resume.yaml
var exampleCV []byte

// Result records each workspace file as created (true) or kept (false).
type Result map[string]bool

// Init fills in missing entries only. Optional setup runs after preflight,
// and preview runs only if this invocation created both YAML files.
func Init(target string, setup func() (bool, error), preview func() (map[string][]byte, error)) (Result, error) {
	if strings.TrimSpace(target) == "" {
		return nil, errors.New("workspace path is required")
	}
	target = filepath.Clean(target)
	dirs := []string{".", "templates"}
	files := []struct {
		name string
		data []byte
	}{
		{"config.yaml", exampleConfig},
		{"resume.yaml", exampleCV},
	}

	for _, name := range dirs {
		if _, err := check(filepath.Join(target, name), true); err != nil {
			return nil, err
		}
	}
	fresh := preview != nil
	for _, file := range files {
		exists, err := check(filepath.Join(target, file.name), false)
		if err != nil {
			return nil, err
		}
		fresh = fresh && !exists
	}
	result := Result{}
	for _, name := range []string{"resume-modern.html", "resume-modern.pdf"} {
		exists, err := check(filepath.Join(target, name), false)
		if fresh && err != nil {
			return nil, err
		}
		if exists {
			result[name] = false
		}
	}
	var pdf bool
	if setup != nil {
		var err error
		pdf, err = setup()
		if err != nil {
			return nil, err
		}
	}
	if pdf {
		files[0].data = bytes.Replace(exampleConfig, []byte("formats: [html]"), []byte("formats: [html, pdf]"), 1)
	}
	if err := os.MkdirAll(target, 0700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(target)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	for _, dir := range dirs[1:] {
		if err := root.MkdirAll(dir, 0700); err != nil {
			return nil, fmt.Errorf("%s: %w", target, err)
		}
	}
	for _, file := range files {
		created, err := create(root, file.name, file.data)
		if err != nil {
			return nil, err
		}
		result[file.name] = created
		fresh = fresh && created
	}
	if fresh {
		outputs, err := preview()
		if err != nil {
			return nil, err
		}
		for name, data := range outputs {
			created, err := create(root, name, data)
			if err != nil {
				return nil, err
			}
			result[name] = created
		}
	}
	return result, nil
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
