package render

import (
	"os"
	"strings"
	"testing"

	"github.com/rivo/uniseg"
)

func TestPlainText(t *testing.T) {
	doc := map[string]any{
		"basics": map[string]any{
			"name": "Zoë 東京", "label": "\x1b[31mDeveloper\x1b[0m", "image": "hidden", "custom": "hidden",
			"summary":  "**Go** & [docs](https://example.org) ![private](hidden)",
			"url":      "https://example.org/" + strings.Repeat("e\u0301", 32) + "東京",
			"profiles": []any{map[string]any{"network": "Git", "username": "zoe"}},
		},
		"objective":    "Learn",
		"work":         []any{map[string]any{"position": "Engineer", "name": "Studio", "highlights": []any{"First item with enough words to wrap onto a second line under the first word.", "", "Second\titem\u202e"}}},
		"volunteer":    []any{map[string]any{"organization": "Club"}},
		"education":    []any{map[string]any{"area": "  ", "unknown": "hidden"}},
		"awards":       []any{map[string]any{"title": "Best"}},
		"certificates": []any{map[string]any{"name": "Exam"}},
		"publications": []any{map[string]any{"name": "Book", "authors": []any{"A", "B"}}},
		"skills":       []any{map[string]any{"name": "Languages", "keywords": []any{"Go", "日本語"}}, map[string]any{"name": "Tools", "keywords": []any{"Git"}}},
		"languages":    []any{map[string]any{"language": "Dutch", "fluency": "Native"}},
		"interests":    []any{map[string]any{"name": "Hiking"}},
		"references":   []any{map[string]any{"availableOnRequest": true}},
		"projects":     []any{map[string]any{"name": "Project", "roles": []any{"Lead"}}},
		"meta":         "hidden", "custom": "hidden",
	}
	data, err := os.ReadFile("testdata/plain.golden")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.ReplaceAll(string(data), "\r\n", "\n")
	for _, name := range []string{"unicode", "ascii"} {
		if name == "ascii" {
			want = strings.NewReplacer("┌", "+", "┬", "+", "┐", "+", "└", "+", "┴", "+", "┘", "+", "│", "|", "─", "-").Replace(want)
		}
		got := string(plainText(name, doc))
		if got != want {
			t.Errorf("%s:\n%s", name, got)
		}
		for line := range strings.SplitSeq(got, "\n") {
			if width := uniseg.StringWidth(line); width > 20 && width != 80 {
				t.Errorf("%d cells: %q", width, line)
			}
		}
	}
}
