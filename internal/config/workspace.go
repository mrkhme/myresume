package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
	"go.yaml.in/yaml/v4"
)

// Workspace contains effective settings. File paths are resolved, HTTP paths are not.
type Workspace struct {
	original   []byte
	ConfigFile string // Empty when no configuration file was read.
	RawResume  string // Effective resume.default before path cleaning, for safe initialization.
	Version    int
	Resume     struct{ Default string }
	Templates  struct{ Default, Directory string }
	Output     struct{ Directory string }
	Builds     []Build
	Server     struct {
		Host     string
		Port     int
		Cache    bool
		Download bool
	}
	Publications []Publication
}

type Publication struct {
	Path, Resume, Template string
	Download               bool
	ExpiresAt              time.Time // Exclusive UTC boundary. Zero means no expiry.
}

func rawDefaults() Workspace {
	var w Workspace
	w.Version = 1
	w.Resume.Default = "resume.yaml"
	w.Templates.Default = "modern"
	w.Templates.Directory = "templates"
	w.Output.Directory = "."
	w.Server.Host = "127.0.0.1"
	w.Server.Port = 8080
	w.Server.Cache = true
	w.Server.Download = true
	return w
}

// Defaults resolves the built-in settings without reading files or the environment.
func Defaults(dir string) Workspace {
	w := rawDefaults()
	w.resolvePaths(dir)
	w.UseDefaultPublication()
	return w
}

// UseDefaultPublication replaces the publication list with the effective defaults.
func (w *Workspace) UseDefaultPublication() {
	w.Publications = []Publication{{Path: "/", Resume: w.Resume.Default, Template: w.Templates.Default, Download: w.Server.Download}}
}

func resolve(dir, name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(dir, name)
}

// GlobalFile returns the user's shared configuration path without creating it.
func GlobalFile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Abs(filepath.Join(home, ".myresume", "config.yaml"))
}

func automaticFile(cwd string) (string, error) {
	// A broken link is a selected configuration that must fail when read.
	local := filepath.Join(cwd, "config.yaml")
	if _, err := os.Lstat(local); !errors.Is(err, os.ErrNotExist) {
		return local, err
	}
	global, err := GlobalFile()
	if err != nil {
		return "", err
	}
	_, err = os.Lstat(global)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return global, err
}

// Load reads only the selected workspace. Pass an empty file for automatic
// config.yaml lookup and only explicitly set CLI options, keyed by config path.
func Load(cwd, file string, overrides map[string]string) (Workspace, error) {
	base := cwd
	if file != "" {
		file = resolve(cwd, file)
		base = filepath.Dir(file)
	} else {
		var err error
		file, err = automaticFile(cwd)
		if err != nil {
			return Workspace{ConfigFile: file}, err
		}
	}
	w := rawDefaults()
	if file != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			return Workspace{ConfigFile: file}, err
		}
		w.ConfigFile = file
		w.original = data
		if err := w.decode(data); err != nil {
			return Workspace{ConfigFile: file}, fmt.Errorf("%s: %w", file, err)
		}
	}
	if err := w.resolveOptions(cwd, base, overrides); err != nil {
		return Workspace{ConfigFile: file}, err
	}
	if w.Publications == nil {
		w.UseDefaultPublication()
	}
	return w, nil
}

// These fields accept scalar command line and environment overrides.
func (w *Workspace) options() map[string]any {
	return map[string]any{
		"resume.default":      &w.Resume.Default,
		"templates.default":   &w.Templates.Default,
		"templates.directory": &w.Templates.Directory,
		"output.directory":    &w.Output.Directory,
		"server.host":         &w.Server.Host,
		"server.port":         &w.Server.Port,
		"server.cache":        &w.Server.Cache,
		"server.download":     &w.Server.Download,
	}
}

func (w *Workspace) resolvePaths(base string) {
	w.RawResume = w.Resume.Default
	w.Resume.Default = resolve(base, w.Resume.Default)
	w.Output.Directory = resolve(base, w.Output.Directory)
	if w.ConfigFile != "" {
		base = filepath.Dir(w.ConfigFile)
	}
	w.Templates.Directory = resolve(base, w.Templates.Directory)
}

func (w *Workspace) resolveOptions(cwd, base string, overrides map[string]string) error {
	w.resolvePaths(base)
	v := viper.New()
	v.SetEnvPrefix("MYRESUME")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	fields := w.options()
	for key, value := range overrides {
		if _, ok := fields[key]; !ok {
			return fmt.Errorf("unknown option %s", key)
		}
		v.Set(key, value)
	}
	for key, dest := range fields {
		if !v.IsSet(key) {
			continue
		}
		value := v.GetString(key)
		if key == "resume.default" {
			w.RawResume = value
		}
		switch key {
		case "resume.default", "templates.directory", "output.directory":
			if strings.TrimSpace(value) != "" {
				value = resolve(cwd, value)
			}
		}
		var raw any = value
		var err error
		switch dest.(type) {
		case *int:
			raw, err = strconv.Atoi(value)
		case *bool:
			raw, err = strconv.ParseBool(value)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		if err := assign(key, dest, raw); err != nil {
			return err
		}
	}
	for i := range w.Publications {
		p := &w.Publications[i]
		p.Resume = resolve(base, p.Resume)
		if p.Template == "" || v.IsSet("templates.default") {
			p.Template = w.Templates.Default
		}
		if v.IsSet("server.download") {
			p.Download = w.Server.Download
		}
	}
	return nil
}

// Validate the source before applying overrides. In particular, Viper's
// automatic conversions must not turn a malformed YAML value into a default.
func (w *Workspace) decode(data []byte) error {
	var docs []any
	if err := yaml.Load(data, &docs, yaml.WithAllDocuments()); err != nil {
		return err
	}
	if len(docs) != 1 {
		return errors.New("expected one YAML document")
	}
	root, ok := docs[0].(map[string]any)
	if !ok {
		return errors.New("expected a YAML mapping")
	}
	fields := w.options()
	for section, value := range root {
		switch section {
		case "builds", "publications":
			continue
		case "version":
			if value != 1 {
				return errors.New("version: expected integer 1")
			}
		case "resume", "templates", "output", "server":
			entries, ok := value.(map[string]any)
			if !ok {
				return fmt.Errorf("%s: expected a mapping", section)
			}
			for key, val := range entries {
				path := section + "." + key
				if err := assign(path, fields[path], val); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("%s: unknown field", section)
		}
	}
	// Publications inherit the server default regardless of YAML key order.
	if value, ok := root["publications"]; ok {
		if err := w.decodePublications(value); err != nil {
			return err
		}
	}
	return w.decodeBuilds(root["builds"])
}

func (w *Workspace) decodePublications(value any) error {
	items, ok := value.([]any)
	if !ok {
		return errors.New("publications: expected a list")
	}
	// An explicit empty list disables the default publication.
	w.Publications = make([]Publication, 0, len(items))
	for i, item := range items {
		prefix := fmt.Sprintf("publications[%d]", i)
		fields, ok := item.(map[string]any)
		if !ok {
			return fmt.Errorf("%s: expected a mapping", prefix)
		}
		route := "slug"
		_, slug := fields["slug"]
		if _, legacy := fields["path"]; legacy {
			if slug {
				return fmt.Errorf("%s: cannot combine slug and path", prefix)
			}
			route = "path"
		} else if !slug {
			return fmt.Errorf("%s.slug: required", prefix)
		}
		p := Publication{Download: w.Server.Download}
		dest := map[string]any{route: &p.Path, "resume": &p.Resume, "template": &p.Template, "download": &p.Download}
		for key, val := range fields {
			if key == "expires" {
				date, _ := val.(string)
				day, err := time.Parse(time.DateOnly, date)
				if err != nil {
					return fmt.Errorf("%s.expires: expected a quoted date in YYYY-MM-DD format", prefix)
				}
				p.ExpiresAt = day.AddDate(0, 0, 1)
				continue
			}
			if err := assign(prefix+"."+key, dest[key], val); err != nil {
				return err
			}
		}
		if !strings.HasPrefix(p.Path, "/") {
			return fmt.Errorf("%s.%s: expected a route starting with /", prefix, route)
		}
		if p.Resume == "" {
			return fmt.Errorf("%s.resume: required", prefix)
		}
		w.Publications = append(w.Publications, p)
	}
	return nil
}

func assign(path string, dest, value any) error {
	switch field := dest.(type) {
	case *string:
		s, ok := value.(string)
		if !ok || strings.TrimSpace(s) == "" {
			return fmt.Errorf("%s: expected non-empty text", path)
		}
		*field = s
	case *int:
		n, ok := value.(int)
		if !ok || n < 1 || n > 65535 {
			return fmt.Errorf("%s: expected a port in 1..65535", path)
		}
		*field = n
	case *bool:
		b, ok := value.(bool)
		if !ok {
			return fmt.Errorf("%s: expected a boolean", path)
		}
		*field = b

	default:
		return fmt.Errorf("%s: unknown field", path)
	}
	return nil
}
