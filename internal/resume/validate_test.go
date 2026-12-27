package resume

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/workspace"
)

func TestStarterCVs(t *testing.T) {
	for _, example := range []bool{false, true} {
		dir := t.TempDir()
		if err := workspace.Init(dir, example); err != nil {
			t.Fatal(err)
		}
		doc, err := Load(filepath.Join(dir, "master-resume.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		doc["extension"] = []any{true, nil}
		doc["custom"] = map[string]any{"nested": 42}
		if err := Validate(doc); err != nil {
			t.Fatal(err)
		}
	}
}

func TestIssues(t *testing.T) {
	doc, err := readJSON([]byte(`{"skills":[{"level":98765}],"basics":{"profiles":[{"url":"private.example"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	err = Validate(doc.(map[string]any))
	if err == nil {
		t.Fatal("accepted invalid CV")
	}
	msg := err.Error()
	if !strings.HasPrefix(msg, "basics.profiles[0].url: expected format uri") || !strings.Contains(msg, "\nskills[0].level: expected string") || strings.Count(msg, "\n") != 1 || strings.Contains(msg, "private") || strings.Contains(msg, "98765") {
		t.Fatal(msg)
	}
}
