// Package server publishes resume snapshots on the effective publication routes.
package server

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"path"
	"regexp"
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
	version   string
	files     map[string]fingerprint
	elapsed   time.Duration
	mu        sync.Mutex
	pdf       atomic.Pointer[[]byte]
}

type route struct {
	expiresAt time.Time
	page      *publication
	download  bool
	disabled  bool
	failure   string
}
type routes map[string]route

var uuid = regexp.MustCompile(`(?i)[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}`)

// Redact masks private publication identifiers, including in nested paths.
func Redact(text string) string { return uuid.ReplaceAllString(text, "[private]") }

func Expired(end, now time.Time) bool { return !end.IsZero() && !now.Before(end) }

func DownloadPath(route string) string { return path.Join(route, "download") }

// Server swaps complete route tables so that a request sees one version.
type Server struct {
	now       func() time.Time
	current   atomic.Pointer[routes]
	pdf       func(context.Context, []byte) ([]byte, error)
	available bool
	watch     bool
	logger    *log.Logger
	Level     slog.Level
	host      string
	port      int
	lastError string
}

func (s *Server) logf(level slog.Level, format string, args ...any) {
	if level >= s.Level && s.logger != nil {
		s.logger.Print(Redact(fmt.Sprintf(format, args...)))
	}
}

func New(w config.Workspace, pdf func(context.Context, []byte) ([]byte, error), available bool, logger *log.Logger, watch bool) (*Server, error) {
	s := &Server{pdf: pdf, available: available, logger: logger, now: time.Now, watch: watch}
	if err := s.update(w, false); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Server) update(w config.Workspace, refresh bool) error {
	next := make(routes)
	old := s.current.Load()
	for _, p := range w.Publications {
		if !strings.HasPrefix(p.Path, "/") || path.Clean(p.Path) != p.Path || strings.ContainsAny(p.Path, "\\?#%") || strings.ContainsFunc(p.Path, unicode.IsControl) {
			return fmt.Errorf("invalid publication path %q", Redact(p.Path))
		}
		download := DownloadPath(p.Path)
		for _, key := range []string{p.Path, download} {
			if _, exists := next[key]; exists {
				return fmt.Errorf("conflicting publication path %q", Redact(key))
			}
		}
		var previous route
		if old != nil {
			previous = (*old)[p.Path]
		}
		page := previous.page
		var failure string
		if page == nil || page.source != p || page.directory != w.Templates.Directory || page.cache != w.Server.Cache || page.changed() {
			var err error
			page, err = prepare(p, w.Templates.Directory, w.Server.Cache)
			if err != nil {
				if !refresh {
					return fmt.Errorf("publication %q: %s", Redact(p.Path), Redact(err.Error()))
				}
				// Retry on the next poll without interrupting unrelated routes.
				failure = err.Error()
			} else if page.snapshot.Type == "html" {
				if s.watch {
					page.version = rand.Text()
				}
				page.snapshot.HTML = withControls(page.snapshot.HTML, p.Path, p.Download && s.available, page.version)
			}
		}
		next[p.Path] = route{page: page, expiresAt: p.ExpiresAt, failure: failure}
		next[download] = route{page: page, download: true, disabled: !p.Download, expiresAt: p.ExpiresAt}
	}
	s.current.Store(&next)
	if refresh {
		s.changes(old, next)
		if w.Server.Host != s.host || w.Server.Port != s.port {
			s.logf(slog.LevelInfo, "Listen address changed. Restart myresume serve to apply it.")
		}
	}
	s.host, s.port = w.Server.Host, w.Server.Port
	return nil
}

func prepare(p config.Publication, directory string, cache bool) (*publication, error) {
	start := time.Now()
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
	page.elapsed = time.Since(start)
	for _, name := range snapshot.Dependencies {
		if _, css := snapshot.CSSFiles[name]; !css {
			page.files[name] = identify(name)
		}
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
	// A former HTML route may now be another publication's download.
	if !ok || match.disabled || Expired(match.expiresAt, s.now()) || (match.download && r.Header.Get(versionHeader) != "") {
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
				s.logf(slog.LevelError, "PDF unavailable: %v", err)
			}
			http.Error(w, "PDF unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="resume.pdf"`)
	} else if match.page.snapshot.Type == "txt" {
		content = match.page.snapshot.Text
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	} else {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if match.page.version != "" {
			w.Header().Set(versionHeader, match.page.version)
		}
	}
	w.Header().Set("Content-Length", fmt.Sprint(len(content)))
	if r.Method == http.MethodGet {
		_, _ = w.Write(content)
	}
}

func (s *Server) download(ctx context.Context, p *publication) ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if pdf := p.pdf.Load(); pdf != nil {
		s.logf(slog.LevelDebug, "PDF cache hit")
		return *pdf, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	start := time.Now()
	data, err := s.pdf(ctx, p.snapshot.Print)
	if err == nil {
		status := "disabled"
		if p.cache {
			p.pdf.Store(&data)
			status = "miss, stored"
		}
		s.logf(slog.LevelDebug, "PDF rendered in %s (cache %s)", time.Since(start), status)
	}
	return data, err
}
