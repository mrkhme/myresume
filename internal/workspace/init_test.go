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
	return map[string][]byte{"resume.html": []byte("page"), "resume.pdf": []byte("pdf")}, nil
}

func TestInit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my cv", "personal")
	result, err := Init(dir, nil, preview)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result, Result{"config.yaml": true, "resume.yaml": true, "resume.html": true, "resume.pdf": true}) {
		t.Fatalf("created: %v", result)
	}
	got := tree(t, dir)
	want := map[string]string{
		"./": "", "assets/": "", "assets/images/": "", "assets/logos/": "", "templates/": "", "resumes/": "",
		"config.yaml": string(exampleConfig), "resume.yaml": string(exampleCV), "resume.html": "page", "resume.pdf": "pdf",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected layout: %v", got)
	}
	if !strings.Contains(got["config.yaml"], "# formats: [html, pdf]") {
		t.Fatal("missing example for fixed formats")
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
	for _, name := range []string{"templates", "resume.yaml", "resume.html", "resume.pdf", "assets", "config.yaml", "target"} {
		t.Run(name, func(t *testing.T) {
			dir, other := t.TempDir(), t.TempDir()
			target := dir
			path := filepath.Join(dir, name)
			var err error
			switch name {
			case "templates":
				err = os.WriteFile(path, []byte("existing"), 0600)
			case "resume.yaml", "resume.html":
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
			setup := func() error { t.Fatal("setup before preflight"); return nil }
			if _, err := Init(target, setup, preview); err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("expected conflict at %s: %v", name, err)
			}
			if !reflect.DeepEqual(before, tree(t, dir)) || len(tree(t, other)) != 1 {
				t.Fatal("unexpected writes")
			}
		})
	}
}

func TestRepeat(t *testing.T) {
	dir := t.TempDir()
	if _, err := Init(dir, nil, preview); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"config.yaml", "resume.yaml", "resume.html", "resume.pdf", ".gitignore", "resumes/custom.yaml"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("custom: "+name+"\r\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	want := tree(t, dir)
	if err := os.Remove(filepath.Join(dir, "templates")); err != nil {
		t.Fatal(err)
	}
	result, err := Init(dir, nil, unexpectedPreview)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result, Result{"config.yaml": false, "resume.yaml": false, "resume.html": false, "resume.pdf": false}) {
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
	for _, name := range []string{"resume.html", "resume.pdf"} {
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
		if created, ok := result[name]; !ok || created || result["resume.html"] == result["resume.pdf"] {
			t.Fatalf("expected to keep %s: %v", name, result)
		}
		got := tree(t, dir)
		if got[name] != "custom" || got["resume.html"] == "" || got["resume.pdf"] == "" {
			t.Fatalf("unexpected files: %v", got)
		}
	}
}

func TestInitFailureOrder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")
	failure := errors.New("download failed")
	if _, err := Init(dir, func() error { return failure }, preview); !errors.Is(err, failure) {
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
