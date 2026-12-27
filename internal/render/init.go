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

// Init creates a new local template, optionally inlining the HTML blocks.
func Init(directory, name string, flat bool) error {
	if !validName(name) {
		return fmt.Errorf("invalid template name %q", name)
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
	var blocks []string
	for _, block := range []string{"header", "summary", "work", "education", "skills"} {
		data, err := starter.ReadFile("starter/" + block + ".html")
		if err != nil {
			return err
		}
		content := strings.TrimSpace(string(data))
		if !flat {
			def := fmt.Sprintf("{{define %q -}}\n%s\n{{- end}}\n", block, content)
			if err := write("components/"+block+".html", def); err != nil {
				return err
			}
			content = fmt.Sprintf("{{template %q .}}", block)
		}
		blocks = append(blocks, content)
	}
	css, err := starter.ReadFile("starter/style.css")
	if err != nil {
		return err
	}
	if err := write("style.css", string(css)); err != nil {
		return err
	}
	index, err := starter.ReadFile("starter/index.html")
	if err != nil {
		return err
	}
	return write("index.html", strings.Replace(string(index), "<!-- blocks -->", strings.Join(blocks, "\n"), 1))
}
