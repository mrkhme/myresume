package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEditorSource(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("MYRESUME_RESUME_DEFAULT", "")
	config := filepath.Join(dir, "cv", "config.yaml")
	if err := os.Mkdir(filepath.Dir(config), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte("builds: [{name: default, template: modern, formats: [html]}]\nresume: {default: dev.yml}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := editCommand()
	cmd.Flags().String("config", config, "")
	for _, tt := range []struct {
		args []string
		want string
	}{
		{nil, filepath.Join(dir, "cv", "dev.yml")},
		{[]string{"other.yaml"}, filepath.Join(dir, "other.yaml")},
	} {
		w, err := sourceWorkspace(cmd, tt.args)
		if err != nil || w.Resume.Default != tt.want {
			t.Fatalf("source %q, want %q: %v", w.Resume.Default, tt.want, err)
		}
	}
}
