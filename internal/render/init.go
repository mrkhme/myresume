package render

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed starter
var starter embed.FS

// Init creates a new local template, optionally inlining the blocks.
func Init(directory, name, kind string, flat bool) error {
	if !validName(name) {
		return fmt.Errorf("invalid template name %q", name)
	}
	if kind != "html" && kind != "md" {
		return fmt.Errorf("invalid template type %q: expected html or md", kind)
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	dest := filepath.Join(directory, name)
	if err := os.Mkdir(dest, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()
	if !flat {
		if err := root.Mkdir("components", 0700); err != nil {
			return err
		}
	}
	write := func(path, content string) error {
		f, err := root.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = f.WriteString(content)
		return errors.Join(err, f.Close())
	}
	if kind == "html" {
		css, err := starter.ReadFile("starter/style.css")
		if err != nil {
			return err
		}
		if err := write("style.css", string(css)); err != nil {
			return err
		}
	}
	writeBlock := write
	if flat {
		writeBlock = nil
	}
	index, err := starterIndex(kind, writeBlock)
	if err != nil {
		return err
	}
	return write("index."+kind, string(index))
}

// A nil writer inlines the components, including for the built-in modern-md.
func starterIndex(kind string, writeBlock func(string, string) error) ([]byte, error) {
	var blocks []string
	for _, block := range []string{"header", "summary", "work", "education", "skills"} {
		data, err := starter.ReadFile("starter/" + block + "." + kind)
		if err != nil {
			return nil, err
		}
		content := strings.TrimSpace(string(data))
		if writeBlock != nil {
			def := fmt.Sprintf("{{define %q -}}\n%s\n{{- end}}\n", block, content)
			if err := writeBlock("components/"+block+"."+kind, def); err != nil {
				return nil, err
			}
			content = fmt.Sprintf("{{template %q .}}", block)
			if kind == "md" {
				content = fmt.Sprintf("{{- template %q .}}", block)
			}
		}
		blocks = append(blocks, content)
	}
	if kind == "md" {
		return []byte(strings.Join(blocks, "\n") + "\n"), nil
	}
	index, err := starter.ReadFile("starter/index.html")
	if err != nil {
		return nil, err
	}
	return []byte(strings.Replace(string(index), "<!-- blocks -->", strings.Join(blocks, "\n"), 1)), nil
}
