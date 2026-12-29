package importer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func scanPage(ctx context.Context, data []byte, page int) ([]Block, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	input := bytes.NewReader(data)

	dir, err := os.MkdirTemp("", "myresume-ocr-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	return runOCR(ctx, dir, input, page, ocrCommand)
}

func ocrCommand(ctx context.Context, dir string, in io.Reader, limit int64, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "OPENAI_API_KEY=")
	cmd.Stdin = in
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(out, limit+1))
	if err != nil || int64(len(data)) > limit {
		cmd.Process.Kill()
		cmd.Wait()
		return nil, errors.New("OCR output limit")
	}
	return data, cmd.Wait()
}

func runOCR(ctx context.Context, dir string, in io.Reader, page int, run func(context.Context, string, io.Reader, int64, string, ...string) ([]byte, error)) ([]Block, error) {
	langs, err := run(ctx, dir, nil, 8192, "tesseract", "--list-langs")
	if err != nil {
		return nil, fmt.Errorf("page %d: install Tesseract for OCR", page)
	}
	for _, lang := range []string{"nld", "eng"} {
		if !strings.Contains("\n"+strings.ReplaceAll(string(langs), "\r", "")+"\n", "\n"+lang+"\n") {
			return nil, fmt.Errorf("page %d: install Tesseract language data for %s", page, lang)
		}
	}
	p := strconv.Itoa(page)
	image, err := run(ctx, dir, in, 32<<20, "pdftoppm", "-f", p, "-l", p, "-singlefile", "-scale-to", "3000", "-png", "-")
	if err != nil || len(image) == 0 {
		return nil, fmt.Errorf("page %d: cannot rasterize PDF, check Poppler (pdftoppm)", page)
	}
	tsv, err := run(ctx, dir, bytes.NewReader(image), 2<<20, "tesseract", "stdin", "stdout", "-l", "nld+eng", "tsv")
	if err == nil {
		if blocks := ocrBlocks(string(tsv), page); len(blocks) > 0 {
			return blocks, nil
		}
	}
	return nil, fmt.Errorf("page %d: OCR failed or found no readable text", page)
}

func ocrBlocks(tsv string, page int) []Block {
	var words []pdfWord
	for row := range strings.SplitSeq(tsv, "\n") {
		if !strings.HasPrefix(row, "5\t") {
			continue
		}
		fields := strings.SplitN(row, "\t", 12)
		if len(fields) != 12 || len(words) >= 10000 {
			return nil
		}
		var pos [4]float64
		for i := range pos {
			v, err := strconv.Atoi(fields[6+i])
			if err != nil || v < 0 || v > 3000 {
				return nil
			}
			pos[i] = float64(v)
		}
		confidence, err := strconv.ParseFloat(fields[10], 64)
		if err != nil || math.IsNaN(confidence) || confidence < 0 || confidence > 100 {
			return nil
		}
		word := strings.TrimSpace(fields[11])
		if word == "" {
			continue
		}
		// Carry uncertainty through the same line grouping as positioned PDF words.
		if confidence < 80 {
			word = "\x00" + word
		}
		words = append(words, pdfWord{word, pos[0], pos[1], pos[0] + pos[2], pos[1] + pos[3]})
	}
	if len(words) == 0 {
		return nil
	}
	var blocks []Block
	for _, b := range pdfLines(words, page) {
		if !strings.Contains(b.Text, "\x00") {
			blocks = append(blocks, b)
			continue
		}
		for cell := range strings.SplitSeq(b.Text, "\t") {
			blocks = append(blocks, Block{Source: b.Source, Text: strings.ReplaceAll(cell, "\x00", ""), Review: strings.Contains(cell, "\x00")})
		}
	}
	return append(blocks, Block{Review: true, Text: fmt.Sprintf("Verify OCR on page %d", page)})
}
