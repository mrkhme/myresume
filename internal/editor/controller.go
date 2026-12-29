package editor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/mrkhme/myresume/internal/chromium"
	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
	"github.com/mrkhme/myresume/internal/resume"
)

type controller struct {
	path, template, directory string
	saved                     []byte
	changed                   bool
	pdf                       func(context.Context, []byte) ([]byte, error)
}

func open(path, template, directory string) (*controller, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".yaml", ".yml":
	default:
		return nil, errors.New("edit expects a .yaml or .yml file")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("edit expects a regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, errors.New("edit expects UTF-8 text")
	}
	return &controller{path: path, template: template, directory: directory, saved: data, pdf: chromium.PDF}, nil
}

func (c *controller) dirty() bool { return c.changed }

type response struct {
	Revision int    `json:"revision,omitempty"`
	Review   []int  `json:"review,omitempty"`
	Action   string `json:"action"`
	Text     string `json:"text,omitempty"`
	Name     string `json:"name,omitempty"`
	HTML     string `json:"html,omitempty"`
	Error    string `json:"error,omitempty"`
}

func (c *controller) handle(raw string) string {
	var req struct {
		Action, Name string
		Text         *string
		Revision     int
	}
	var r response
	err := json.Unmarshal([]byte(raw), &req)
	r.Action = req.Action
	r.Revision = req.Revision
	switch {
	case err != nil:
		err = errors.New("invalid editor request")
	case req.Action == "load":
		r.Text, r.Name = string(c.saved), filepath.Base(c.path)
	case req.Action == "dirty":
		c.changed = true
	case req.Text == nil:
		err = errors.New("missing editor text")
	case req.Action == "save":
		err = c.save(*req.Text)
	case req.Action == "preview" || req.Action == "pdf":
		err = c.render(&r, *req.Text, req.Name)
	default:
		err = errors.New("unknown editor action")
	}
	if err != nil {
		r.Error = err.Error()
	}
	out, _ := json.Marshal(r)
	return string(out)
}

func (c *controller) render(r *response, text, name string) error {
	doc, err := resume.DecodeYAML(c.path, []byte(text))
	if err != nil {
		return err
	}
	if err = resume.Validate(doc); err != nil {
		return err
	}
	if r.Action == "pdf" {
		if err = c.export(doc, name); err != nil {
			return err
		}
		r.Name = name
	} else {
		page, err := render.PrepareHTML(c.template, c.directory, c.path, doc)
		if err != nil {
			return err
		}
		r.HTML = string(page.HTML)
		r.Review = reviewLines(text)
	}
	return nil
}

func (c *controller) save(text string) error {
	info, err := os.Lstat(c.path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0222 == 0 {
		return errors.New("expected a writable regular YAML file")
	}
	// Textareas normalize line endings to LF.
	if bytes.Contains(c.saved, []byte("\r\n")) && !strings.Contains(text, "\r") {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	tmp, err := os.CreateTemp(filepath.Dir(c.path), ".myresume-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(text)
	if err == nil {
		err = tmp.Chmod(info.Mode().Perm())
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	current, err := os.ReadFile(c.path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, c.saved) {
		return errors.New("file changed outside the editor, save cancelled")
	}
	if err = os.Rename(tmp.Name(), c.path); err != nil {
		return err
	}
	c.saved = []byte(text)
	c.changed = false
	return nil
}

func (c *controller) export(doc map[string]any, name string) error {
	if !config.SafeName(name) || !strings.EqualFold(filepath.Ext(name), ".pdf") {
		return errors.New("choose a .pdf filename without folders")
	}
	page, err := render.PrepareBuild(c.template, c.directory, c.path, doc, []string{"pdf"})
	if err != nil {
		return err
	}
	data, err := c.pdf(context.Background(), page.Print)
	if err != nil {
		return err
	}
	target := filepath.Join(filepath.Dir(c.path), name)
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err = errors.Join(err, f.Close()); err != nil {
		os.Remove(target)
		return err
	}
	return nil
}
