package workspace

import (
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

func TestInit(t *testing.T) {
	for _, example := range []bool{false, true} {
		dir := filepath.Join(t.TempDir(), "my cv", "personal")
		if err := Init(dir, example); err != nil {
			t.Fatal(err)
		}
		got := tree(t, dir)
		want := map[string]string{"./": "", "assets/": "", "assets/images/": "", "assets/logos/": "", "templates/": "", "dist/": "", "resumes/": "", "config.yaml": "version: 1\n", "master-resume.yaml": got["master-resume.yaml"]}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("unexpected layout: %v", got)
		}
		var config map[string]any
		if err := yaml.Load([]byte(got["config.yaml"]), &config); err != nil || len(config) != 1 || config["version"] != 1 {
			t.Fatalf("config: %v, %v", config, err)
		}
		var cv struct {
			Basics map[string]string
			Work   []map[string]string
		}
		if err := yaml.Load([]byte(got["master-resume.yaml"]), &cv); err != nil {
			t.Fatal(err)
		}
		if example {
			if cv.Basics["name"] != "Alex Example" || len(cv.Work) != 1 || cv.Work[0]["position"] == "" {
				t.Fatalf("example: %+v", cv)
			}
		} else if cv.Basics == nil || len(cv.Basics)+len(cv.Work) != 0 {
			t.Fatalf("empty CV: %+v", cv)
		}
	}
}

func TestConflicts(t *testing.T) {
	for _, name := range []string{"dist", "master-resume.yaml", "assets", "config.yaml", "target"} {
		t.Run(name, func(t *testing.T) {
			dir, other := t.TempDir(), t.TempDir()
			target := dir
			path := filepath.Join(dir, name)
			var err error
			switch name {
			case "dist":
				err = os.WriteFile(path, []byte("existing"), 0600)
			case "master-resume.yaml":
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
			if err := Init(target, false); err == nil || !strings.Contains(err.Error(), name) {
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
	if err := Init(dir, false); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"config.yaml", "master-resume.yaml", ".gitignore", "resumes/custom.yaml"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("custom: "+name+"\r\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	want := tree(t, dir)
	for _, example := range []bool{true, false} {
		if err := os.Remove(filepath.Join(dir, "dist")); err != nil {
			t.Fatal(err)
		}
		if err := Init(dir, example); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(tree(t, dir), want) {
			t.Fatal("unexpected change")
		}
	}
}
