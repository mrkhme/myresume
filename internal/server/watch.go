package server

import (
	"context"
	"crypto/sha256"
	"os"
	"slices"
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
	return false
}

// Watch reloads configuration and affected publications until cancellation.
// If a new configuration is invalid, an old route may have been revoked.
func (s *Server) Watch(ctx context.Context, load func() (config.Workspace, error)) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	var lastError string
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			err := s.refresh(load)
			if err != nil {
				if err.Error() != lastError {
					lastError = err.Error()
					s.logger.Printf("Publications unavailable: %v", err)
				}
			} else if lastError != "" {
				s.logger.Print("Publications restored")
				lastError = ""
			}
		}
	}
}

func (s *Server) refresh(load func() (config.Workspace, error)) error {
	w, err := load()
	if err == nil {
		err = s.update(w, true)
	}
	if err != nil {
		s.current.Store(nil)
	}
	return err
}
