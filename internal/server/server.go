// Package server publishes resume snapshots on the effective publication routes.
package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
	"github.com/mrkhme/myresume/internal/resume"
)

type publication struct {
	source    config.Publication
	directory string
	cache     bool
	snapshot  render.Snapshot
	files     map[string]fingerprint
	mu        sync.Mutex
	pdf       []byte
}

type route struct {
	expiresAt time.Time
	page      *publication
	download  bool
}
type routes map[string]route

// Server swaps complete route tables so that a request sees one version.
type Server struct {
	now     func() time.Time
	current atomic.Pointer[routes]
	pdf     func(context.Context, []byte) ([]byte, error)
	logger  *log.Logger
}

func New(w config.Workspace, pdf func(context.Context, []byte) ([]byte, error), logger *log.Logger) (*Server, error) {
	s := &Server{pdf: pdf, logger: logger, now: time.Now}
	if err := s.update(w, false); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Server) update(w config.Workspace, watching bool) error {
	next := make(routes)
	old := s.current.Load()
	for _, p := range w.Publications {
		if !strings.HasPrefix(p.Path, "/") || path.Clean(p.Path) != p.Path || strings.ContainsAny(p.Path, "\\?#%") || strings.ContainsFunc(p.Path, unicode.IsControl) {
			return fmt.Errorf("invalid publication path %q", p.Path)
		}
		download := path.Join(p.Path, "download")
		for _, key := range []string{p.Path, download} {
			if _, exists := next[key]; exists {
				return fmt.Errorf("conflicting publication path %q", key)
			}
		}
		var previous route
		var known bool
		if old != nil {
			previous, known = (*old)[p.Path]
		}
		page := previous.page
		if page == nil || page.source != p || page.directory != w.Templates.Directory || page.cache != w.Server.Cache || page.changed() {
			var err error
			page, err = prepare(p, w.Templates.Directory, w.Server.Cache)
			if err != nil {
				if !watching {
					return fmt.Errorf("publication %q: %w", p.Path, err)
				}
				// Retry on the next poll without interrupting unrelated routes.
				if !known || previous.page != nil {
					s.logger.Printf("Publication %q unavailable: %v", p.Path, err)
				}
			}
		}
		next[p.Path] = route{page: page, expiresAt: p.ExpiresAt}
		next[download] = route{page: page, download: true, expiresAt: p.ExpiresAt}
	}
	s.current.Store(&next)
	return nil
}

func prepare(p config.Publication, directory string, cache bool) (*publication, error) {
	doc, err := resume.Load(p.Resume)
	if err != nil {
		return nil, err
	}
	if err := resume.Validate(doc); err != nil {
		return nil, fmt.Errorf("%s: %w", p.Resume, err)
	}
	snapshot, err := render.Prepare(p.Template, directory, p.Resume, doc)
	if err != nil {
		return nil, err
	}
	page := &publication{source: p, directory: directory, cache: cache, snapshot: snapshot, files: make(map[string]fingerprint)}
	for _, name := range snapshot.Dependencies {
		page.files[name] = identify(name)
	}
	return page, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	current := s.current.Load()
	if current == nil {
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		return
	}
	match, ok := (*current)[r.URL.Path]
	if !ok || (!match.expiresAt.IsZero() && !s.now().Before(match.expiresAt)) {
		http.NotFound(w, r)
		return
	}
	if match.page == nil {
		http.Error(w, "Publication unavailable", http.StatusServiceUnavailable)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	content := match.page.snapshot.HTML
	if match.download {
		var err error
		content, err = s.download(r.Context(), match.page)
		if err != nil {
			if r.Context().Err() == nil {
				s.logger.Printf("PDF unavailable: %v", err)
			}
			http.Error(w, "PDF unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="resume.pdf"`)
	} else {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	}
	w.Header().Set("Content-Length", fmt.Sprint(len(content)))
	if r.Method == http.MethodGet {
		_, _ = w.Write(content)
	}
}

func (s *Server) download(ctx context.Context, p *publication) ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pdf != nil {
		return p.pdf, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := s.pdf(ctx, p.snapshot.Print)
	if err == nil && p.cache {
		p.pdf = data
	}
	return data, err
}
