package importer

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/klippa-app/go-pdfium"
	pdferr "github.com/klippa-app/go-pdfium/errors"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"
	"golang.org/x/text/unicode/norm"
)

var errPDF = errors.New("invalid PDF or PDF resource limit exceeded")

func readPDF(ctx context.Context, path string, ocr bool) ([]Block, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, errPDF
	}
	defer f.Close()
	const limit = 20 << 20
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit || !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
		return nil, errPDF
	}
	pages, err := pdfPages(ctx, data)
	if err != nil {
		return nil, err
	}
	var blocks []Block
	for i, page := range pages {
		if page == nil {
			if !ocr {
				return nil, fmt.Errorf("PDF page %d requires OCR (--ocr)", i+1)
			}
			page, err = scanPage(ctx, data, i+1)
			if err != nil {
				return nil, err
			}
		}
		blocks = append(blocks, page...)
	}
	return blocks, nil
}

func pdfPages(ctx context.Context, data []byte) ([][]Block, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// PDFium normally mounts the host filesystem and forwards diagnostics.
	config := wazero.NewRuntimeConfigInterpreter().WithCoreFeatures(api.CoreFeaturesV2 | experimental.CoreFeaturesExceptionHandling).
		WithMemoryLimitPages(4096).WithCloseOnContextDone(true)
	pool, err := webassembly.Init(webassembly.Config{Context: ctx, MaxTotal: 1, RuntimeConfig: config, FSConfig: wazero.NewFSConfig(), Stdout: io.Discard, Stderr: io.Discard})
	if err != nil {
		return nil, errPDF
	}
	defer pool.Close()
	r, err := pool.GetInstance(time.Second)
	if err != nil {
		return nil, errPDF
	}
	defer r.Close()
	doc, err := r.OpenDocument(&requests.OpenDocument{File: &data})
	if errors.Is(err, pdferr.ErrPassword) || errors.Is(err, pdferr.ErrSecurity) {
		return nil, errors.New("encrypted PDF")
	}
	if err != nil {
		return nil, errPDF
	}
	rev, err := r.FPDF_GetSecurityHandlerRevision(&requests.FPDF_GetSecurityHandlerRevision{Document: doc.Document})
	if err != nil {
		return nil, errPDF
	}
	if rev.SecurityHandlerRevision != -1 {
		return nil, errors.New("encrypted PDF")
	}
	count, err := r.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil || count.PageCount < 1 || count.PageCount > 50 {
		return nil, errPDF
	}
	pages := make([][]Block, count.PageCount)
	for i := range pages {
		p := requests.Page{ByIndex: &requests.PageByIndex{Document: doc.Document, Index: i}}
		pages[i], err = pdfPage(r, p, i+1)
		if err != nil {
			return nil, err
		}
	}
	return pages, nil
}

func pdfPage(r pdfium.Pdfium, p requests.Page, page int) ([]Block, error) {
	objects, err := r.FPDFPage_CountObjects(&requests.FPDFPage_CountObjects{Page: p})
	if err != nil || objects.Count < 0 {
		return nil, errPDF
	}
	if objects.Count == 0 {
		return []Block{}, nil
	}
	rotation, err := r.FPDFPage_GetRotation(&requests.FPDFPage_GetRotation{Page: p})
	if err != nil {
		return nil, errPDF
	}
	// Bound the number of per-character allocations made outside WebAssembly.
	tp, err := r.FPDFText_LoadPage(&requests.FPDFText_LoadPage{Page: p})
	if err != nil {
		return nil, errPDF
	}
	n, err := r.FPDFText_CountChars(&requests.FPDFText_CountChars{TextPage: tp.TextPage})
	_, closeErr := r.FPDFText_ClosePage(&requests.FPDFText_ClosePage{TextPage: tp.TextPage})
	if err != nil || closeErr != nil || n.Count < 0 || n.Count > 20000 {
		return nil, errPDF
	}
	text, err := r.GetPageTextStructured(&requests.GetPageTextStructured{Page: p, Mode: requests.GetPageTextStructuredModeChars})
	if err != nil {
		return nil, errPDF
	}
	var words []pdfWord
	var word pdfWord
	var s strings.Builder
	finish := func() {
		if s.Len() != 0 {
			word.text = norm.NFKC.String(s.String())
			words = append(words, word)
			s.Reset()
		}
	}
	readable := false
	for _, ch := range text.Chars {
		if strings.TrimSpace(ch.Text) == "" {
			finish()
			continue
		}
		if ch.Text == "�" {
			return nil, nil
		}
		readable = readable || strings.ContainsFunc(ch.Text, unicode.IsLetter) || strings.ContainsFunc(ch.Text, unicode.IsDigit)
		b := ch.PointPosition
		l, t, right, bottom := b.Left, -b.Top, b.Right, -b.Bottom
		for k := 0; k < int(rotation.PageRotation); k++ {
			l, t, right, bottom = -bottom, l, -t, right
		}
		// A period has a much smaller bounding box than the letters beside it.
		gap := max(2, max(bottom-t, word.bottom-word.top)*.65)
		if s.Len() != 0 && (l-word.right > gap || t > word.bottom || bottom < word.top) {
			finish()
		}
		if s.Len() == 0 {
			word = pdfWord{"", l, t, right, bottom}
		} else {
			word.left = min(word.left, l)
			word.right = max(word.right, right)
			word.top = min(word.top, t)
			word.bottom = max(word.bottom, bottom)
		}
		s.WriteString(ch.Text)
	}
	finish()
	if !readable {
		return nil, nil
	}
	return pdfLines(words, page), nil
}

type pdfWord struct {
	text                     string
	left, top, right, bottom float64
}

func pdfLines(words []pdfWord, page int) []Block {
	slices.SortStableFunc(words, func(a, b pdfWord) int { return cmp.Compare(a.top, b.top) })
	source := fmt.Sprintf("page %d", page)
	var blocks []Block
	for len(words) > 0 {
		first := words[0]
		h := first.bottom - first.top
		n := 1
		for n < len(words) && words[n].top <= first.top+h*.75 {
			n++
		}
		row := words[:n]
		words = words[n:]
		slices.SortStableFunc(row, func(a, b pdfWord) int { return cmp.Compare(a.left, b.left) })
		var line strings.Builder
		for i, w := range row {
			if i > 0 {
				if w.left-row[i-1].right > 1.5*h {
					line.WriteByte('\t')
				} else {
					line.WriteByte(' ')
				}
			}
			line.WriteString(w.text)
		}
		text := line.String()
		title, start, _ := period(text)
		blocks = append(blocks, Block{Text: text, Source: source, Review: title == "" && start != ""})
	}
	return blocks
}
