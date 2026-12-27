package cli

import (
	"log"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/server"
)

func TestMarkdownCV(t *testing.T) {
	buildFixture(t)
	buildFile(t, "cv.md", "**Go**")
	buildFile(t, "config.yaml", "publications: [{path: /dev, resume: cv.md}]")
	for _, args := range [][]string{{"validate", "cv.md"}, {"build", "cv.md", "--format", "html"}} {
		if code, _, diag := invoke(args...); code != 0 {
			t.Fatal(diag)
		}
	}
	const want = "<strong>Go</strong>"
	checkPage(t, "dist/index.html", want)
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	w, err := config.Load(cwd, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	h, err := server.New(w, nil, log.Default())
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest("GET", "/dev", nil))
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), want) {
		t.Fatal(rr.Code, rr.Body.String())
	}
}
