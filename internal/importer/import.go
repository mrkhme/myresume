// Package importer converts local CV documents to validated YAML.
package importer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/mrkhme/myresume/internal/resume"
	"go.yaml.in/yaml/v4"
)

type Block struct {
	Text, Style, Source string
	Table, Row, Col     int
	Review              bool
}

type Options struct {
	OCR     bool
	Suggest func(context.Context, []string) []string
}

func Import(ctx context.Context, path, target string, opts Options) (int, error) {
	switch strings.ToLower(filepath.Ext(target)) {
	case ".yaml", ".yml":
	default:
		return 0, errors.New("specify a new .yaml or .yml file with -o")
	}
	if _, err := os.Lstat(target); err == nil {
		return 0, errors.New("output already exists")
	} else if !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	ext := strings.ToLower(filepath.Ext(path))
	if opts.OCR && ext != ".pdf" {
		return 0, errors.New("--ocr requires a PDF file")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return 0, errors.New("expected a regular local input file")
	}
	var blocks []Block
	switch ext {
	case ".docx":
		blocks, err = readDOCX(path)
	case ".pdf":
		blocks, err = readPDF(ctx, path, opts.OCR)
	case ".doc":
		blocks, err = readDOC(ctx, path)
	default:
		return 0, errors.New("expected a .docx, .doc or .pdf file")
	}
	if err != nil {
		return 0, err
	}
	doc, notes := recognize(blocks)
	if opts.Suggest != nil && len(notes) > 0 && len(doc) > 0 && resume.Validate(doc) == nil {
		notes = opts.Suggest(ctx, notes)
	}
	data, err := encode(doc, notes)
	if err != nil {
		return 0, err
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	return len(notes), writeNew(target, data)
}

func encode(doc map[string]any, notes []string) ([]byte, error) {
	if len(doc) == 0 {
		return nil, errors.New("no reliable CV fields found")
	}
	data, err := yaml.Dump(doc, yaml.WithLineWidth(-1))
	if err != nil {
		return nil, errors.New("cannot encode imported CV")
	}
	for _, note := range notes {
		note = strings.Map(func(r rune) rune {
			if !unicode.IsPrint(r) {
				return ' '
			}
			return r
		}, note)
		data = fmt.Appendf(data, "# REVIEW: %s\n", note)
	}
	decoded, err := resume.DecodeYAML("import.yaml", data)
	if err != nil || resume.Validate(decoded) != nil {
		return nil, errors.New("imported CV failed JSON Resume validation")
	}
	return data, nil
}

func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err = errors.Join(err, f.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}
