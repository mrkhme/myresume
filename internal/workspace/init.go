// Package workspace creates the local files used by myresume.
package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const exampleCV = `basics:
  name: Alex Example
  label: Software Engineer
work:
  - name: Example Studio
    position: Developer
    startDate: "2024-01"
`

// Init fills in missing entries only. Existing configuration is never interpreted.
func Init(target string, example bool) error {
	if strings.TrimSpace(target) == "" {
		return errors.New("workspace path is required")
	}
	target = filepath.Clean(target)
	cv := "basics: {}\n"
	if example {
		cv = exampleCV
	}
	dirs := []string{".", "resumes", "templates", "assets", "assets/images", "assets/logos", "dist"}
	files := []struct{ name, content string }{
		{"config.yaml", "version: 1\n"},
		{"master-resume.yaml", cv},
	}

	// Check parents before children so even a dangling assets link is rejected.
	for _, name := range dirs {
		if err := check(filepath.Join(target, name), true); err != nil {
			return err
		}
	}
	for _, file := range files {
		if err := check(filepath.Join(target, file.name), false); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(target, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(target)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, dir := range dirs[1:] {
		if err := root.MkdirAll(dir, 0700); err != nil {
			return fmt.Errorf("%s: %w", target, err)
		}
	}
	for _, file := range files {
		f, err := root.OpenFile(file.name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if errors.Is(err, os.ErrExist) {
			if err := check(filepath.Join(target, file.name), false); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return fmt.Errorf("%s: %w", target, err)
		}
		_, writeErr := f.WriteString(file.content)
		if err := errors.Join(writeErr, f.Close()); err != nil {
			return fmt.Errorf("%s: %w", target, err)
		}
	}
	return nil
}

func check(path string, dir bool) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s: refusing symbolic link", path)
	}
	if dir && !info.IsDir() {
		return fmt.Errorf("%s: expected a directory", path)
	}
	if !dir && !info.Mode().IsRegular() {
		return fmt.Errorf("%s: expected a regular file", path)
	}
	return nil
}
