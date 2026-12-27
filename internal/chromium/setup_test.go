package chromium

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

func TestAvailable(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	r, dir, err := installation()
	if err != nil {
		t.Skip(err)
	}
	if Available() {
		t.Fatal("missing renderer considered available")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(executable(dir), []byte("fixture"), 0700); err != nil {
		t.Fatal(err)
	}
	key := runtime.GOOS + "/" + runtime.GOARCH
	t.Cleanup(func() { releases[key] = r })
	fixture := r
	fixture.filesHash, err = digest(dir)
	if err != nil {
		t.Fatal(err)
	}
	releases[key] = fixture
	if !Available() {
		t.Fatal("intact renderer unavailable")
	}
	if err := os.WriteFile(executable(dir), []byte("damaged"), 0700); err != nil {
		t.Fatal(err)
	}
	if Available() {
		t.Fatal("damaged renderer considered available")
	}
}

func TestInstall(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "renderer")
	name := filepath.Base(executable(dir))
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	header := zip.FileHeader{Name: "chrome-headless-shell-test/" + name}
	header.SetMode(0700)
	f, err := writer.CreateHeader(&header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("binary")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Write(archive.Bytes())
	}))
	defer server.Close()
	line := fmt.Sprintf("%s %x\n", name, sha256.Sum256([]byte("binary")))
	r := release{"test", fmt.Sprintf("%x", sha256.Sum256(archive.Bytes())), fmt.Sprintf("%x", sha256.Sum256([]byte(line)))}
	for i := 0; i < 2; i++ {
		if err := r.install(t.Context(), dir, server.URL); err != nil {
			t.Fatal(err)
		}
	}
	if requests.Load() != 1 || !r.valid(dir) {
		t.Fatal("expected one verified download")
	}
	if err := os.WriteFile(executable(dir), []byte("broken"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := r.install(t.Context(), dir, server.URL); err != nil {
		t.Fatal(err)
	}
	if requests.Load() != 2 || !r.valid(dir) {
		t.Fatal("missing repair")
	}
	r.archiveHash = "wrong"
	other := filepath.Join(t.TempDir(), "other")
	if err := r.install(t.Context(), other, server.URL); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("expected checksum error, got %v", err)
	}
	if _, err := os.Stat(other); !os.IsNotExist(err) {
		t.Fatal("activated invalid download")
	}
}

func TestSetupIntegration(t *testing.T) {
	if os.Getenv("MYRESUME_TEST_SETUP") != "1" {
		t.Skip("requires explicit download opt-in")
	}
	if err := Setup(t.Context()); err != nil {
		t.Fatal(err)
	}
}
