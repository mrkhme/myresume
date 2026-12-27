// Package chromium installs and runs a pinned Chrome Headless Shell.
package chromium

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const Version = "159.0.8154.112"

type release struct {
	platform, archiveHash, filesHash string
}

var releases = map[string]release{
	"windows/amd64": {"win64", "7ad3b156ffc0c19e6cb6ecb2767c00b4d97496425d1792688e1a98bed58e8ccd", "4a56dc133bcb22c411ac113df0a81d2a8e50a24e0805c41fdeddd9fc45c73899"},
	"linux/amd64":   {"linux64", "698e182d4e1144476a76e1453057a7cd8b4a5532270ff8813942df620b02a802", "f064627f75d03327043ae8e0ac55f7bcddf666c41d9046bb99223852a179950b"},
	"linux/arm64":   {"linux-arm64", "c9133d3f2ab193c266b6b5611e65d30813c8168896e15d00440df4030757bd00", "c8a526ce83e9c590dd38b6f13f74f82cdb3b071c51e4276a6d03e366ccff4b28"},
	"darwin/amd64":  {"mac-x64", "07deeee4d25bd2e561f7c5c215dd777e0d691f2088956f73d473323a8d3075a8", "500f3b9439d546364093a5aa95219a86a9654f92bcd53b53f672689037d0d80d"},
	"darwin/arm64":  {"mac-arm64", "8f64b835cbc04ab0a6f6cf014fcf5b1acd97bc386045e96d5e3d8fddc9714a54", "5358309cf34131fa05624f251847907009e9ee55de328fb9a2383effa376a123"},
}

func installation() (release, string, error) {
	key := runtime.GOOS + "/" + runtime.GOARCH
	r, ok := releases[key]
	if !ok {
		return r, "", fmt.Errorf("PDF renderer unavailable for %s", key)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return r, "", err
	}
	return r, filepath.Join(home, ".myresume", "bin", "chromium-"+Version+"-"+r.platform), nil
}

func executable(dir string) string {
	name := "chrome-headless-shell"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(dir, name)
}

// Hash every file, including the browser's libraries, in a platform-independent order.
func digest(dir string) (string, error) {
	var entries []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return errors.New("unexpected renderer file type")
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		entries = append(entries, fmt.Sprintf("%s %x\n", filepath.ToSlash(rel), h.Sum(nil)))
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(entries)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(entries, "")))), nil
}

func (r release) valid(dir string) bool {
	info, err := os.Stat(executable(dir))
	if err != nil || !info.Mode().IsRegular() || runtime.GOOS != "windows" && info.Mode()&0100 == 0 {
		return false
	}
	sum, err := digest(dir)
	return err == nil && sum == r.filesHash
}

// Available verifies the managed installation locally without downloading it.
func Available() bool {
	r, dir, err := installation()
	return err == nil && r.valid(dir)
}

func Setup(ctx context.Context) error {
	r, dir, err := installation()
	if err != nil {
		return err
	}
	url := fmt.Sprintf("https://storage.googleapis.com/chrome-for-testing-public/%s/%s/chrome-headless-shell-%s.zip", Version, r.platform, r.platform)
	return r.install(ctx, dir, url)
}

func (r release) install(ctx context.Context, dir, url string) error {
	if r.valid(dir) {
		return nil
	}
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(parent, ".setup-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	archive := filepath.Join(tmp, "download.zip")
	if err := download(ctx, url, archive, r.archiveHash); err != nil {
		return err
	}
	stage := filepath.Join(tmp, "chrome-headless-shell-"+r.platform)
	if err := extract(archive, tmp); err != nil {
		return err
	}
	if !r.valid(stage) {
		return errors.New("invalid extracted renderer")
	}
	if _, err := os.Lstat(dir); err == nil {
		if r.valid(dir) {
			return nil
		}
		// Preserve damaged or unrecognized content instead of deleting it.
		if err := os.Rename(dir, dir+".old-"+filepath.Base(tmp)); err != nil {
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.Rename(stage, dir)
}

func download(ctx context.Context, url, path, want string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("renderer download: %s", resp.Status)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, 256<<20))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != want {
		return errors.New("renderer download failed SHA-256 verification")
	}
	return nil
}

// Only unpack a previously verified archive. Reject links and non-local paths.
func extract(path, dir string) error {
	z, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer z.Close()
	for _, entry := range z.File {
		if !entry.Mode().IsRegular() || !fs.ValidPath(entry.Name) || !filepath.IsLocal(entry.Name) {
			return errors.New("invalid renderer archive entry")
		}
		target := filepath.Join(dir, entry.Name)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		if err := extractFile(entry, target); err != nil {
			return err
		}
	}
	return nil
}

func extractFile(entry *zip.File, target string) error {
	src, err := entry.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600|entry.Mode().Perm()&0100)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	closeErr := dst.Close()
	if err != nil {
		return err
	}
	return closeErr
}
