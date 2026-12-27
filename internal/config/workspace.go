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
	ConfigFile string // Empty when no configuration file was read.
	Version    int
	Resume     struct{ Default string }
	Templates  struct{ Default, Directory string }
	Output     struct {
		Directory string
		Formats   []string // nil selects formats automatically at build time.
	}
	Server struct {
		Host  string
		Port  int
		Cache bool
	}
	Publications []Publication
}

type Publication struct {
	Path, Resume, Template string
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
	return w
}

// Defaults resolves the built-in settings without reading files or the environment.
func Defaults(dir string) Workspace {
	w := rawDefaults()
	w.resolvePaths(dir)
	w.defaultPublication()
	return w
}

func (w *Workspace) defaultPublication() {
	if w.Publications == nil {
		w.Publications = []Publication{{Path: "/", Resume: w.Resume.Default, Template: w.Templates.Default}}
	}
}

func resolve(dir, name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(dir, name)
}

// Load reads only the selected workspace. Pass an empty file for automatic
// config.yaml lookup and only explicitly set CLI options, keyed by config path.
func Load(cwd, file string, overrides map[string]string) (Workspace, error) {
	explicit := file != ""
	if !explicit {
		file = "config.yaml"
	}
	file = resolve(cwd, file)
	data, err := os.ReadFile(file)
	if err != nil && (explicit || !errors.Is(err, os.ErrNotExist)) {
		return Workspace{}, err
	}
	w := rawDefaults()
	if err == nil {
		w.ConfigFile = file
		if err := w.decode(data); err != nil {
			return Workspace{}, fmt.Errorf("%s: %w", file, err)
		}
	}
	if err := w.resolveOptions(cwd, filepath.Dir(file), overrides); err != nil {
		return Workspace{}, err
	}
	w.defaultPublication()
	return w, nil
}

// These fields accept scalar command line and environment overrides.
func (w *Workspace) options() map[string]any {
	return map[string]any{
		"resume.default":      &w.Resume.Default,
		"templates.default":   &w.Templates.Default,
		"templates.directory": &w.Templates.Directory,
		"output.directory":    &w.Output.Directory,
		"output.formats":      &w.Output.Formats,
		"server.host":         &w.Server.Host,
		"server.port":         &w.Server.Port,
		"server.cache":        &w.Server.Cache,
	}
}

func (w *Workspace) resolvePaths(base string) {
	w.Resume.Default = resolve(base, w.Resume.Default)
	w.Templates.Directory = resolve(base, w.Templates.Directory)
	w.Output.Directory = resolve(base, w.Output.Directory)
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
		case *[]string:
			var formats []any
			for _, format := range strings.Split(value, ",") {
				formats = append(formats, strings.TrimSpace(format))
			}
			raw = formats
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
		case "version":
			if value != 1 {
				return errors.New("version: expected integer 1")
			}
		case "publications":
			if err := w.decodePublications(value); err != nil {
				return err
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
	return nil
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
		var p Publication
		dest := map[string]*string{"path": &p.Path, "resume": &p.Resume, "template": &p.Template}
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
			if dest[key] == nil {
				return fmt.Errorf("%s.%s: unknown field", prefix, key)
			}
			if err := assign(prefix+"."+key, dest[key], val); err != nil {
				return err
			}
		}
		if !strings.HasPrefix(p.Path, "/") {
			return fmt.Errorf("%s.path: expected a route starting with /", prefix)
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
	case *[]string:
		list, ok := value.([]any)
		if !ok || len(list) == 0 {
			return fmt.Errorf("%s: expected a non-empty list", path)
		}
		formats := make([]string, len(list))
		for i, item := range list {
			s, ok := item.(string)
			if !ok || (s != "html" && s != "pdf" && s != "md") {
				return fmt.Errorf("%s[%d]: expected html, pdf or md", path, i)
			}
			formats[i] = s
		}
		*field = formats
	default:
		return fmt.Errorf("%s: unknown field", path)
	}
	return nil
}
