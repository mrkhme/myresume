package workspace

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	got := map[string]string{}
	err := fs.WalkDir(os.DirFS(dir), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			got[path+"/"] = ""
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			got[path] = "link"
			return nil
		}
		b, err := os.ReadFile(filepath.Join(dir, path))
		got[path] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func preview() (map[string][]byte, error) {
	return map[string][]byte{"resume-modern.html": []byte("page"), "resume-modern.pdf": []byte("pdf")}, nil
}

func TestInit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my cv", "personal")
	result, err := Init(dir, nil, preview)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result, Result{"config.yaml": true, "resume.yaml": true, "resume-modern.html": true, "resume-modern.pdf": true}) {
		t.Fatalf("created: %v", result)
	}
	got := tree(t, dir)
	want := map[string]string{
		"./": "", "templates/": "",
		"config.yaml": string(exampleConfig), "resume.yaml": string(exampleCV), "resume-modern.html": "page", "resume-modern.pdf": "pdf",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected layout: %v", got)
	}
	if !strings.Contains(got["config.yaml"], "formats: [html]") {
		t.Fatal("missing example for fixed formats")
	}
	if !strings.Contains(got["config.yaml"], "- slug: /") || strings.Contains(got["config.yaml"], "path:") {
		t.Fatal("expected a homepage with slug only")
	}
	var cv struct {
		Basics                             map[string]string
		Work, Education, Skills, Languages []map[string]any
	}
	if err := yaml.Load([]byte(got["resume.yaml"]), &cv); err != nil {
		t.Fatal(err)
	}
	if cv.Basics["name"] != "John Doe" || cv.Basics["summary"] == "" || len(cv.Work) != 2 || len(cv.Education) < 2 || len(cv.Skills) == 0 || len(cv.Languages) == 0 {
		t.Fatalf("example: %+v", cv)
	}
}

func TestConflicts(t *testing.T) {
	for _, name := range []string{"templates", "resume.yaml", "resume-modern.html", "resume-modern.pdf", "config.yaml", "target"} {
		t.Run(name, func(t *testing.T) {
			dir, other := t.TempDir(), t.TempDir()
			target := dir
			path := filepath.Join(dir, name)
			var err error
			switch name {
			case "templates":
				err = os.WriteFile(path, []byte("existing"), 0600)
			case "resume.yaml", "resume-modern.html":
				err = os.Mkdir(path, 0700)
			default:
				if name == "target" {
					target = path
				}
				if err = os.Symlink(other, path); err != nil {
					t.Skip(err)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			before := tree(t, dir)
			setup := func() (bool, error) { t.Fatal("setup before preflight"); return true, nil }
			if _, err := Init(target, setup, preview); err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("expected conflict at %s: %v", name, err)
			}
			if !reflect.DeepEqual(before, tree(t, dir)) || len(tree(t, other)) != 1 {
				t.Fatal("unexpected writes")
			}
		})
	}
}

func TestOptionalPaths(t *testing.T) {
	dir := t.TempDir()
	assets := filepath.Join(dir, "assets")
	if err := os.Mkdir(assets, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"resumes", "assets/photo.jpg"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	before := tree(t, assets)
	if _, err := Init(dir, nil, preview); err != nil {
		t.Fatal(err)
	}
	if tree(t, dir)["resumes"] != "resumes" || !reflect.DeepEqual(tree(t, assets), before) {
		t.Fatal("optional paths changed")
	}
}

func TestRepeat(t *testing.T) {
	dir := t.TempDir()
	setup := func() (bool, error) { return true, nil }
	if _, err := Init(dir, setup, preview); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"config.yaml", "resume.yaml", "resume-modern.html", "resume-modern.pdf", ".gitignore", "custom.yaml"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("custom: "+name+"\r\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	want := tree(t, dir)
	for _, name := range []string{"resumes/", "assets/"} {
		if _, ok := want[name]; ok {
			t.Fatalf("unexpected directory: %s", name)
		}
	}
	if err := os.Remove(filepath.Join(dir, "templates")); err != nil {
		t.Fatal(err)
	}
	result, err := Init(dir, setup, unexpectedPreview)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result, Result{"config.yaml": false, "resume.yaml": false, "resume-modern.html": false, "resume-modern.pdf": false}) {
		t.Fatalf("kept: %v", result)
	}
	if !reflect.DeepEqual(tree(t, dir), want) {
		t.Fatal("unexpected change")
	}
}

func unexpectedPreview() (map[string][]byte, error) {
	return nil, errors.New("unexpected preview")
}

func TestPartialWorkspace(t *testing.T) {
	for _, name := range []string{"config.yaml", "resume.yaml"} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("custom"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Init(dir, nil, unexpectedPreview); err != nil {
			t.Fatal(err)
		}
		got := tree(t, dir)
		if got[name] != "custom" || got["config.yaml"] == "" || got["resume.yaml"] == "" {
			t.Fatalf("unexpected files: %v", got)
		}
	}
}

func TestPreviewAddsOnlyMissingOutputs(t *testing.T) {
	for _, name := range []string{"resume-modern.html", "resume-modern.pdf"} {
		dir := t.TempDir()
		// Another writer can create an output after preflight.
		latePreview := func() (map[string][]byte, error) {
			if err := os.WriteFile(filepath.Join(dir, name), []byte("custom"), 0600); err != nil {
				t.Fatal(err)
			}
			return preview()
		}
		result, err := Init(dir, nil, latePreview)
		if err != nil {
			t.Fatal(err)
		}
		if created, ok := result[name]; !ok || created || result["resume-modern.html"] == result["resume-modern.pdf"] {
			t.Fatalf("expected to keep %s: %v", name, result)
		}
		got := tree(t, dir)
		if got[name] != "custom" || got["resume-modern.html"] == "" || got["resume-modern.pdf"] == "" {
			t.Fatalf("unexpected files: %v", got)
		}
	}
}

func TestInitFailureOrder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")
	failure := errors.New("download failed")
	if _, err := Init(dir, func() (bool, error) { return false, failure }, preview); !errors.Is(err, failure) {
		t.Fatalf("setup error: %v", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("expected no workspace after failed setup: %v", err)
	}
	if _, err := Init(dir, nil, unexpectedPreview); err == nil {
		t.Fatal("expected preview error")
	}
	got := tree(t, dir)
	if got["config.yaml"] == "" || got["resume.yaml"] == "" {
		t.Fatal("missing source files after preview error")
	}
}

func TestShared(t *testing.T) {
	t.Chdir(t.TempDir())
	home := t.TempDir()
	w := Shared{Config: filepath.Join(home, "config.yaml"), Templates: filepath.Join(home, "themes"), Source: "cv/job.yaml", Output: "out", Stem: "job-modern"}
	if err := os.Mkdir("out", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("out/job-modern.html", []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := w.Init(func() (bool, error) { return true, nil }, func() (map[string][]byte, error) {
		return map[string][]byte{"job-modern.html": []byte("new"), "job-modern.pdf": []byte("pdf")}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	global, local := tree(t, home), tree(t, ".")
	if len(global) != 3 || strings.Contains(global["config.yaml"], "publications") || !strings.Contains(global["config.yaml"], "formats: [html, pdf]") || local["cv/job.yaml"] != string(exampleCV) || local["out/job-modern.html"] != "keep" || local["out/job-modern.pdf"] != "pdf" {
		t.Fatal("incorrect shared layout")
	}
	if err := os.Remove("out/job-modern.pdf"); err != nil {
		t.Fatal(err)
	}
	delete(local, "out/job-modern.pdf")
	if _, err := w.Init(nil, unexpectedPreview); err != nil || !reflect.DeepEqual(local, tree(t, ".")) || !reflect.DeepEqual(global, tree(t, home)) {
		t.Fatal("changed on repeat", err)
	}
}

func TestSharedPreflight(t *testing.T) {
	for _, name := range []string{"absolute", "parent", "link", "output", "templates", "config", "source", "local", "overlap"} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			home := t.TempDir()
			w := Shared{Config: filepath.Join(home, "config.yaml"), Templates: filepath.Join(home, "templates"), Source: "cv/job.yaml", Output: "out", Stem: "job-modern"}
			var err error
			switch name {
			case "absolute":
				w.Source = filepath.Join(home, "job.yaml")
			case "parent":
				w.Source = "../job.yaml"
			case "link":
				if err = os.Symlink(home, "cv"); err != nil {
					t.Skip(err)
				}
			case "output":
				err = os.MkdirAll("out/job-modern.pdf", 0700)
			case "templates":
				err = os.WriteFile(w.Templates, nil, 0600)
			case "config":
				err = os.Mkdir(w.Config, 0700)
			case "source":
				err = os.WriteFile("cv", nil, 0600)
			case "overlap":
				w.Output = w.Source
			case "local":
				w.Source = "config.yaml"
			}
			if err != nil {
				t.Fatal(err)
			}
			local, global := tree(t, "."), tree(t, home)
			if _, err := w.Init(func() (bool, error) { t.Fatal("setup before preflight"); return false, nil }, preview); err == nil || !reflect.DeepEqual(local, tree(t, ".")) || !reflect.DeepEqual(global, tree(t, home)) {
				t.Fatal("unsafe init", err)
			}
		})
	}
}
