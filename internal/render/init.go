package render

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed starter modern classic-docx modern-docx
var sources embed.FS

// Init creates a new local template, optionally inlining the blocks.
func Init(directory, name, kind string, flat bool) error {
	if kind != "html" && kind != "md" && kind != "docx" {
		return fmt.Errorf("invalid template type %q: expected html, md or docx", kind)
	}
	return createTemplate(directory, name, "starter", kind, flat)
}

// InitFrom copies a built-in template without resolving local overrides.
func InitFrom(directory, name, source string, flat bool) error {
	b, ok := builtin(source)
	if !ok {
		return fmt.Errorf("unknown built-in template %q", source)
	}
	if b.Type == "txt" {
		return fmt.Errorf("fixed text template %q has no source to copy", source)
	}
	return createTemplate(directory, name, b.Name, b.Type, flat)
}

func createTemplate(directory, name, source, kind string, flat bool) error {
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
	if !flat && kind != "docx" {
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
	index, err := templateIndex(source, kind, flat, write)
	if err != nil {
		return err
	}
	return write("index."+kind, string(index))
}

// Built-in rendering uses a flat index with inline CSS (no local writer).
func templateIndex(source, kind string, flat bool, write func(string, string) error) ([]byte, error) {
	if kind == "docx" {
		return sources.ReadFile(source + "/index.docx")
	}
	dir := "starter/"
	names := []string{"header", "summary", "work", "education", "skills"}
	if source == "modern" {
		dir = "modern/"
		names = []string{"header", "summary", "objective", "work", "skills", "projects", "education",
			"volunteer", "certificates", "awards", "publications", "languages", "interests", "references"}
	}
	var blocks []string
	for _, block := range names {
		data, err := sources.ReadFile(dir + block + "." + kind)
		if err != nil {
			return nil, err
		}
		content := strings.TrimSpace(string(data))
		if !flat {
			def := fmt.Sprintf("{{define %q -}}\n%s\n{{- end}}\n", block, content)
			if err := write("components/"+block+"."+kind, def); err != nil {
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
	index, err := sources.ReadFile(dir + "index.html")
	if err != nil {
		return nil, err
	}
	css, err := sources.ReadFile(dir + "style.css")
	if err != nil {
		return nil, err
	}
	style := `<link rel="stylesheet" href="{{style "style.css"}}">`
	if write == nil {
		style = "<style>\n" + string(css) + "</style>"
	} else if err := write("style.css", string(css)); err != nil {
		return nil, err
	}
	if source == "modern" {
		shared, err := sources.ReadFile(dir + "shared.html")
		if err != nil {
			return nil, err
		}
		if flat {
			index = append(index, shared...)
		} else if err := write("components/shared.html", string(shared)); err != nil {
			return nil, err
		}
	}
	html := strings.Replace(string(index), "<!-- style -->", style, 1)
	return []byte(strings.Replace(html, "<!-- blocks -->", strings.Join(blocks, "\n"), 1)), nil
}
