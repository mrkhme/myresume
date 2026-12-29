package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mrkhme/myresume/internal/workspace"
)

func cleanEnv(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	var w Workspace
	for key := range w.options() {
		t.Setenv("MYRESUME_"+strings.ToUpper(strings.ReplaceAll(key, ".", "_")), "")
	}
}

func writeConfig(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDefaults(t *testing.T) {
	cleanEnv(t)
	parent := t.TempDir()
	writeConfig(t, parent, "invalid: true")
	dir := filepath.Join(parent, "child")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir, "config.yaml", nil); !os.IsNotExist(err) {
		t.Fatalf("explicit: %v", err)
	}
	w, err := Load(dir, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	cv := filepath.Join(dir, "resume.yaml")
	if w.Version != 1 || w.Resume.Default != cv || w.Templates.Default != "modern" ||
		w.Templates.Directory != filepath.Join(dir, "templates") || w.Output.Directory != dir ||
		w.Builds != nil || w.Server.Port != 8080 || w.Server.Host != "127.0.0.1" || !w.Server.Cache ||
		!w.Server.Download || !reflect.DeepEqual(w.Publications, []Publication{{Path: "/", Resume: cv, Template: "modern", Download: true}}) {
		t.Fatalf("defaults: %+v", w)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatal("load wrote files")
	}
	if !reflect.DeepEqual(w, Defaults(dir)) {
		t.Fatal("built-in settings differ from missing configuration")
	}
	if _, err := workspace.Init(dir, nil, nil); err != nil {
		t.Fatal(err)
	}
	w.Builds = []Build{{Name: "default", Template: "modern", Formats: []string{"html"}}}
	w.ConfigFile = filepath.Join(dir, "config.yaml")
	w.original, err = os.ReadFile(w.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir, "", nil)
	if err != nil || !reflect.DeepEqual(w, got) {
		t.Fatalf("generated config: %+v %v", got, err)
	}
	writeConfig(t, dir, "version: 1")
	if got, err := Load(dir, "", nil); err == nil || !strings.Contains(err.Error(), "builds") {
		t.Fatalf("minimal config: %+v %v", got, err)
	}
}

func TestDefaultPublication(t *testing.T) {
	cleanEnv(t)
	cwd, dir := t.TempDir(), t.TempDir()
	path := writeConfig(t, dir, "builds: [{name: default, template: modern, formats: [html]}]\nresume: {default: cv.yaml}\ntemplates: {default: custom}")
	w, err := Load(cwd, path, nil)
	if err != nil || w.Output.Directory != dir || !reflect.DeepEqual(w.Publications, []Publication{
		{Path: "/", Resume: filepath.Join(dir, "cv.yaml"), Template: "custom", Download: true},
	}) {
		t.Fatalf("config: %+v %v", w, err)
	}
	t.Setenv("MYRESUME_RESUME_DEFAULT", "other.yaml")
	w, err = Load(cwd, path, map[string]string{"templates.default": "modern-md"})
	if err != nil || !reflect.DeepEqual(w.Publications, []Publication{
		{Path: "/", Resume: filepath.Join(cwd, "other.yaml"), Template: "modern-md", Download: true},
	}) {
		t.Fatalf("overrides: %+v %v", w, err)
	}
}

func TestPublicationDownloads(t *testing.T) {
	cleanEnv(t)
	dir := t.TempDir()
	const builds = "builds: [{name: default, template: modern, formats: [html]}]\n"
	const disabled = "server: {download: false}\n"
	const pages = "publications: [{slug: /, resume: a}, {slug: /b, resume: b, download: true}, {slug: /c, resume: c, download: false}]\n"
	check := func(data string, server bool, downloads ...bool) {
		t.Helper()
		writeConfig(t, dir, builds+data)
		w, err := Load(dir, "", nil)
		if err != nil || w.Server.Download != server || len(w.Publications) != len(downloads) {
			t.Fatal(w, err)
		}
		for i, want := range downloads {
			if w.Publications[i].Download != want {
				t.Fatalf("publication %d: want download=%t, got %+v", i, want, w.Publications[i])
			}
		}
	}
	check(disabled, false, false)
	check(pages, true, true, true, false)
	check(disabled+pages, false, false, true, false)
	check(pages+disabled, false, false, true, false)
	t.Setenv("MYRESUME_SERVER_DOWNLOAD", "true")
	check(disabled+pages, true, true, true, true)
	check(disabled, true, true)
	t.Setenv("MYRESUME_SERVER_DOWNLOAD", "false")
	check(pages, false, false, false, false)
	t.Setenv("MYRESUME_SERVER_DOWNLOAD", "invalid")
	if _, err := Load(dir, "", nil); err == nil || !strings.Contains(err.Error(), "server.download") {
		t.Fatal(err)
	}
}

func TestPublicationExpiry(t *testing.T) {
	cleanEnv(t)
	dir := t.TempDir()
	writeConfig(t, dir, "builds: [{name: default, template: modern, formats: [html]}]\npublications: [{slug: /, resume: a, expires: '2028-02-29'}, {slug: /dev, resume: b}]")
	w, err := Load(dir, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if w.Publications[0].ExpiresAt != time.Date(2028, 3, 1, 0, 0, 0, 0, time.UTC) || !w.Publications[1].ExpiresAt.IsZero() {
		t.Fatalf("unexpected expiry: %+v", w.Publications)
	}
}

func TestInvalidConfig(t *testing.T) {
	cleanEnv(t)
	dir := t.TempDir()
	for _, tc := range []struct{ input, key string }{
		{"builds: []", "builds"},
		{"builds: [1]", "builds[0]"},
		{"builds: [{name: a, template: x, formats: [html, html]}]", "builds[0].formats[1]"},
		{"builds: [{name: a, template: x, formats: [rtf]}]", "builds[0].formats[0]"},
		{"builds: [{name: a, template: x, formats: [md]}, {name: a, template: y, formats: [pdf]}]", "builds[1].name"},
		{"builds: [{name: x, resume: y}]", "builds[0].resume"},
		{"builds: [{name: a, template: x, formats: [pdf], filename: ../cv}]", "builds[0].filename"},
		{"bad: [", ""}, {"---\nversion: 1\n---\nversion: 1", "document"},
		{"version: 2", "version"}, {"version: '1'", "version"}, {"other: {}", "other"},
		{"server: {prot: 80}", "server.prot"}, {"server: []", "server"},
		{"server: {port: 0}", "server.port"}, {"server: {port: 65536}", "server.port"}, {"server: {port: '80'}", "server.port"},
		{"server: {cache: 'false'}", "server.cache"}, {"server: {cache: null}", "server.cache"},
		{"server: {download: 'false'}", "server.download"},
		{"server: {download: 1}", "server.download"},
		{"server: {download: null}", "server.download"},
		{"publications: [{slug: /, resume: a, download: 'true'}]", "publications[0].download"},
		{"publications: [{slug: /, resume: a, download: 0}]", "publications[0].download"},
		{"publications: [{slug: /, resume: a, download: null}]", "publications[0].download"},
		{"resume: {default: 1}", "resume.default"}, {"templates: {default: ''}", "templates.default"},
		{"output: {formats: []}", "output.formats"}, {"output: {formats: [pdf, docx]}", "output.formats"},
		{"publications: {}", "publications"}, {"publications: [{slug: /}]", "publications[0].resume"},
		{"publications: [{resume: data.yaml}]", "publications[0].slug: required"},
		{"publications: [{slug: null, path: /, resume: a}]", "publications[0]: cannot combine slug and path"},
		{"publications: [{slug: /, path: /, resume: a}]", "publications[0]: cannot combine slug and path"},
		{"publications: [{slug: developer, resume: a}]", "publications[0].slug"},
		{"publications: [{path: developer, resume: a}]", "publications[0].path"},
		{"publications: [{slug: null, resume: a}]", "publications[0].slug"},
		{"publications: [{slug: /, resume: a, foo: 2}]", "publications[0].foo"},
		{"publications: [{slug: /, resume: a, expires: ''}]", "publications[0].expires"},
		{"publications: [{slug: /, resume: a, expires: '2027-02-29'}]", "publications[0].expires"},
		{"publications: [{slug: /, resume: a, expires: 2027-02-28T00:00:00Z}]", "publications[0].expires"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			path := writeConfig(t, dir, tc.input)
			_, err := Load(dir, "", map[string]string{"server.port": "9000"})
			if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), tc.key) {
				t.Errorf("want %s and %s, got %v", path, tc.key, err)
			}
		})
	}
}

func TestPrecedence(t *testing.T) {
	cleanEnv(t)
	dir := t.TempDir()
	const data = "builds: [{name: default, template: modern, formats: [html]}]\n" + `templates:
  default: local
server:
  cache: false
publications:
  - path: /
    resume: cv.yaml
  - slug: /developer
    resume: resumes/dev.yaml
    template: custom
`
	path := writeConfig(t, dir, data)
	check := func(options map[string]string, first, second string, cache bool) {
		t.Helper()
		w, err := Load(dir, "", options)
		if err != nil {
			t.Fatal(err)
		}
		if len(w.Publications) != 2 || w.Publications[0].Template != first || w.Publications[1].Template != second || w.Server.Cache != cache {
			t.Errorf("%+v", w)
		}
	}
	check(nil, "local", "custom", false)
	t.Setenv("MYRESUME_TEMPLATES_DEFAULT", "env")
	t.Setenv("MYRESUME_SERVER_CACHE", "true")
	check(nil, "env", "env", true)
	check(map[string]string{"templates.default": "flag", "server.cache": "false"}, "flag", "flag", false)
	check(nil, "env", "env", true)
	if b, err := os.ReadFile(path); err != nil || string(b) != data {
		t.Fatal("configuration changed")
	}
}

func TestPaths(t *testing.T) {
	cleanEnv(t)
	cwd := t.TempDir()
	dir := filepath.Join(cwd, "cv")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	file := writeConfig(t, dir, `resume:
  default: resumes/dev.yaml
templates:
  directory: themes
output:
  directory: generated
builds: [{name: x, template: modern, formats: [pdf]}]
server:
  host: localhost
  port: 9000
publications:
  - slug: /developer
    resume: resumes/dev.yaml
`)
	w, err := Load(cwd, "cv/config.yaml", nil)
	if err != nil {
		t.Fatal(err)
	}
	if w.Resume.Default != filepath.Join(dir, "resumes/dev.yaml") || w.Publications[0].Resume != w.Resume.Default || w.Publications[0].Path != "/developer" || w.Templates.Directory != filepath.Join(dir, "themes") || w.Output.Directory != filepath.Join(dir, "generated") || w.Server.Port != 9000 || !reflect.DeepEqual(w.Builds[0].Formats, []string{"pdf"}) {
		t.Fatalf("%+v", w)
	}
	t.Setenv("MYRESUME_TEMPLATES_DIRECTORY", "shared")
	t.Setenv("MYRESUME_SERVER_PORT", "7777")
	t.Setenv("MYRESUME_OUTPUT_FORMATS", "html,pdf")
	out := t.TempDir()
	w, err = Load(cwd, file, map[string]string{"resume.default": "other.yaml", "output.directory": out})
	if err != nil {
		t.Fatal(err)
	}
	if w.Resume.Default != filepath.Join(cwd, "other.yaml") || w.Publications[0].Resume != filepath.Join(dir, "resumes/dev.yaml") || w.Templates.Directory != filepath.Join(cwd, "shared") || w.Output.Directory != out || w.Server.Port != 7777 || len(w.Builds[0].Formats) != 1 {
		t.Fatalf("%+v", w)
	}
}

func TestAutomaticConfig(t *testing.T) {
	cleanEnv(t)
	shared := filepath.Join(os.Getenv("HOME"), ".myresume")
	if err := os.Mkdir(shared, 0700); err != nil {
		t.Fatal(err)
	}
	const builds = "builds: [{name: default, template: modern, formats: [html]}]\n"
	global := writeConfig(t, shared, builds+`server: {port: 9090}
resume: {default: cv.yaml}
templates: {directory: themes}
output: {directory: out}
publications: [{slug: /dev, resume: resumes/dev.yaml}]
`)
	cwd := t.TempDir()
	for _, dir := range []string{cwd, t.TempDir()} {
		w, err := Load(dir, "", nil)
		if err != nil || w.ConfigFile != global || w.Server.Port != 9090 ||
			w.RawResume != "cv.yaml" || w.Resume.Default != filepath.Join(dir, "cv.yaml") ||
			w.Templates.Directory != filepath.Join(shared, "themes") || w.Output.Directory != filepath.Join(dir, "out") ||
			len(w.Publications) != 1 || w.Publications[0].Resume != filepath.Join(dir, "resumes/dev.yaml") {
			t.Fatalf("automatic: %+v %v", w, err)
		}
	}
	w, err := Load(cwd, global, nil)
	if err != nil || w.Resume.Default != filepath.Join(shared, "cv.yaml") || w.Output.Directory != filepath.Join(shared, "out") ||
		w.Publications[0].Resume != filepath.Join(shared, "resumes/dev.yaml") {
		t.Fatalf("explicit: %+v %v", w, err)
	}
	t.Run("overrides", func(t *testing.T) {
		t.Setenv("MYRESUME_RESUME_DEFAULT", "../env.yaml")
		t.Setenv("MYRESUME_TEMPLATES_DIRECTORY", "personal")
		w, err := Load(cwd, "", nil)
		if err != nil || w.RawResume != "../env.yaml" || w.Templates.Directory != filepath.Join(cwd, "personal") {
			t.Fatal(w, err)
		}
		w, err = Load(cwd, "", map[string]string{"resume.default": "flag.yaml"})
		if err != nil || w.RawResume != "flag.yaml" || w.Resume.Default != filepath.Join(cwd, "flag.yaml") {
			t.Fatal(w, err)
		}
	})
	abs := filepath.Join(t.TempDir(), "source.yaml")
	writeConfig(t, shared, builds+"resume: {default: '"+strings.ReplaceAll(abs, "'", "''")+"'}")
	if w, err := Load(cwd, "", nil); err != nil || w.Resume.Default != abs || w.RawResume != abs {
		t.Fatal(w, err)
	}
	checkError := func(file, want string) {
		t.Helper()
		w, err := Load(cwd, file, nil)
		if err == nil || !strings.Contains(err.Error(), want) || w.ConfigFile != want {
			t.Fatalf("expected error for %s, got %q %v", want, w.ConfigFile, err)
		}
	}
	checkError("config.yaml", filepath.Join(cwd, "config.yaml"))
	local := writeConfig(t, cwd, "invalid")
	checkError("", local)
	writeConfig(t, cwd, builds)
	writeConfig(t, shared, builds+"server: {port: 9090}")
	if w, err := Load(cwd, "", nil); err != nil || w.ConfigFile != local || w.Server.Port != 8080 {
		t.Fatal(w, err)
	}
	explicit := writeConfig(t, t.TempDir(), builds+"server: {port: 7070}")
	if w, err := Load(cwd, explicit, nil); err != nil || w.ConfigFile != explicit || w.Server.Port != 7070 {
		t.Fatal(w, err)
	}
	cwd = t.TempDir()
	t.Run("dangling", func(t *testing.T) {
		link := filepath.Join(cwd, "config.yaml")
		if err := os.Symlink(filepath.Join(cwd, "missing"), link); err != nil {
			t.Skip(err)
		}
		checkError("", link)
	})
	cwd = t.TempDir()
	writeConfig(t, shared, "invalid")
	checkError("", global)
	if err := os.Mkdir(filepath.Join(cwd, "config.yaml"), 0700); err != nil {
		t.Fatal(err)
	}
	checkError("", filepath.Join(cwd, "config.yaml"))
}
