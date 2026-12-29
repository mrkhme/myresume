package server

import (
	"context"
	"crypto/sha256"
	"log/slog"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/render"
)

// Hash content to detect even same-size replacements on coarse filesystems.
type fingerprint struct {
	sum      [sha256.Size]byte
	readable bool
}

func identify(name string) fingerprint {
	data, err := os.ReadFile(name)
	return fingerprint{sha256.Sum256(data), err == nil}
}

func (p *publication) changed() bool {
	// New components are not yet among the files tracked by the snapshot.
	paths, err := render.ComponentFiles(p.snapshot.TemplatePath)
	if err != nil || !slices.Equal(paths, p.snapshot.ComponentPaths) {
		return true
	}
	for name, prev := range p.files {
		if identify(name) != prev {
			return true
		}
	}
	// A CSS dependency may have been replaced by a symlink since rendering.
	for name, prev := range p.snapshot.CSSFiles {
		data, err := render.ReadCSSFile(p.snapshot.TemplatePath, name)
		if err != nil || sha256.Sum256(data) != prev {
			return true
		}
	}
	return false
}

// Watch reloads configuration and affected publications until cancellation.
// If a new configuration is invalid, an old route may have been revoked.
func (s *Server) Watch(ctx context.Context, load func() (config.Workspace, error)) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			s.refresh(load)
		}
	}
}

func (s *Server) refresh(load func() (config.Workspace, error)) error {
	w, err := load()
	if err == nil {
		err = s.update(w, true)
	}
	if err != nil {
		if old := s.current.Swap(nil); old != nil {
			s.dropped(*old, nil)
		}
		if err.Error() != s.lastError {
			s.lastError = err.Error()
			s.logf(slog.LevelError, "Publications unavailable: %v", err)
		}
	} else if s.lastError != "" {
		s.lastError = ""
		s.logf(slog.LevelInfo, "Publications restored")
	}
	return err
}

// LogDetails describes the prepared snapshots once the listener is ready.
func (s *Server) LogDetails() {
	current := s.current.Load()
	if current == nil || s.Level > slog.LevelDebug {
		return
	}
	for _, r := range *current {
		if !r.download && r.page != nil {
			s.details(r.page)
		}
	}
}

func (s *Server) details(p *publication) {
	if s.Level > slog.LevelDebug {
		return
	}
	files := strings.Join(p.snapshot.LocalFiles, ", ")
	if p.snapshot.Type == "txt" {
		files = "built-in " + p.source.Template + " (plain text)"
	} else if p.snapshot.TemplatePath == "" {
		files = "built-in " + p.source.Template + "/index.html"
	}
	s.logf(slog.LevelDebug, "Rendered %s in %s. Source: %s. Template files: %s. Embedded assets: %d", p.source.Path, p.elapsed, p.source.Resume, files, p.snapshot.EmbeddedFiles)
}

func (s *Server) changes(old *routes, next routes) {
	var before routes
	if old != nil {
		before = *old
		s.dropped(before, next)
	}
	for path, r := range next {
		previous, found := before[path]
		if r.download || r == previous && found {
			continue
		}
		switch {
		case r.failure != "":
			s.logf(slog.LevelError, "Publication %q unavailable: %s", path, r.failure)
		case old == nil:
			// A single message announces recovery from invalid configuration.
		case !found || previous.download:
			s.logf(slog.LevelInfo, "Publication %q added", path)
		case previous.page == nil:
			s.logf(slog.LevelInfo, "Publication %q restored", path)
		default:
			s.logf(slog.LevelInfo, "Publication %q updated", path)
		}
		if r.page != nil {
			s.details(r.page)
		}
	}
}

func (s *Server) dropped(before, next routes) {
	for path, r := range before {
		if r.download {
			continue
		}
		current, found := next[path]
		if next != nil && (!found || current.download) {
			s.logf(slog.LevelInfo, "Publication %q removed", path)
		}
		// Don't block a reload on an in-flight PDF render.
		if r.page != nil && current.page != r.page && r.page.pdf.Load() != nil {
			s.logf(slog.LevelInfo, "Publication %q PDF cache cleared", path)
		}
	}
}
