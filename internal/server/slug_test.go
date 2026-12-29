package server

import (
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/mrkhme/myresume/internal/config"
)

func TestPublicationSlug(t *testing.T) {
	t.Setenv("MYRESUME_SERVER_DOWNLOAD", "")
	t.Setenv("MYRESUME_TEMPLATES_DEFAULT", "")
	t.Setenv("MYRESUME_TEMPLATES_DIRECTORY", "")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "resume.yaml"), "basics: {name: Alex}")
	for _, key := range []string{"path", "slug"} {
		write(t, filepath.Join(dir, "config.yaml"), "builds: [{name: default, template: modern, formats: [html]}]\npublications: [{"+key+": /team/dev, resume: resume.yaml}]")
		w, err := config.Load(dir, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		var calls atomic.Int32
		s := start(t, w, &calls)
		for _, route := range []string{"/team/dev", "/team/dev/download"} {
			if r := request(s, "GET", route); r.Code != 200 || !strings.Contains(r.Body.String(), "Alex") {
				t.Fatal(key, route, r.Code)
			}
		}
		if calls.Load() != 1 {
			t.Fatal(key, calls.Load())
		}
	}
}
