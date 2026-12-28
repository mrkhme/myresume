package chromium

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var ErrNotInstalled = errors.New("PDF renderer missing or damaged; run myresume setup")

// PDF prints self-contained, trusted template output in a fresh browser profile.
// It never attempts installation, including when called by the HTTP server.
func PDF(ctx context.Context, html []byte) ([]byte, error) {
	r, dir, err := installation()
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !r.valid(dir) {
		return nil, ErrNotInstalled
	}
	tmp, err := os.MkdirTemp("", "myresume-pdf-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	input := filepath.Join(tmp, "index.html")
	output := filepath.Join(tmp, "cv.pdf")
	// Apply the policy before parsing any template content. Keep standards mode.
	const prefix = `<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline' data:; img-src data:; font-src data:; base-uri 'none'">`
	if err := os.WriteFile(input, append([]byte(prefix), html...), 0600); err != nil {
		return nil, err
	}
	path := filepath.ToSlash(input)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	page := url.URL{Scheme: "file", Path: path}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable(dir),
		"--headless", "--enable-logging=stderr", "--log-file="+filepath.Join(tmp, "debug.log"), "--disable-gpu", "--disable-background-networking", "--no-proxy-server",
		"--host-resolver-rules=MAP * ~NOTFOUND", "--disable-extensions", "--no-pdf-header-footer",
		"--user-data-dir="+filepath.Join(tmp, "profile"), "--print-to-pdf="+output, page.String())
	cmd.Dir = tmp
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("Chromium PDF export failed: %w", err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
		return nil, errors.New("Chromium produced an invalid PDF")
	}
	return data, nil
}
