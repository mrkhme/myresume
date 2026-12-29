package editor

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestReviewLines(t *testing.T) {
	const marked = "# REVIEW: repeated"
	for _, tc := range []struct {
		text string
		want []int
	}{
		{marked + "\r\nbasics:\r\n  " + marked + "\r\n  name: Reader\r\n" + marked, []int{1, 3, 5}},
		{"basics: {} " + marked + "\n# ordinary " + marked + "\n", nil},
		{"basics:\n  summary: |\n    " + marked + "\n" + marked, []int{4}},
		{"basics:\n  summary: \"line\n    " + marked + "\"\n  name: '" + marked + "'", nil},
		{"basics: {}\n" + marked + "\n" + marked + "\n", []int{2, 3}},
	} {
		if got := reviewLines(tc.text); !slices.Equal(got, tc.want) {
			t.Errorf("reviewLines(%q)=%v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestReviewSave(t *testing.T) {
	c := example(t)
	input := "basics:\n  name: Reader\n  # REVIEW: unknown name\n# REVIEW: unknown period\n"
	if r := c.send(t, "save", input, ""); r.Error != "" {
		t.Fatal(r.Error)
	}
	if r := c.send(t, "preview", input, ""); r.Error != "" || !slices.Equal(r.Review, []int{3, 4}) || strings.Contains(r.HTML, "REVIEW") {
		t.Fatalf("review %v, %s", r.Review, r.Error)
	}
	if r := c.send(t, "preview", input+"[", ""); r.Error == "" || len(r.Review) != 0 {
		t.Fatal("expected error without review points")
	}
	if r := c.send(t, "preview", original, ""); r.Error != "" || len(r.Review) != 0 {
		t.Fatal("stale review points")
	}
	draft := "basics:\n  name: Writer\n# REVIEW: unknown period\n"
	if r := c.send(t, "preview", draft, ""); r.Error != "" || !slices.Equal(r.Review, []int{3}) {
		t.Fatal("preview after edits", r.Error)
	}
	c.pdf = func(_ context.Context, page []byte) ([]byte, error) {
		if strings.Contains(string(page), "REVIEW") || !strings.Contains(string(page), "Writer") {
			t.Fatal("incorrect PDF content")
		}
		return []byte("pdf"), nil
	}
	if r := c.send(t, "pdf", draft, "cv.pdf"); r.Error != "" {
		t.Fatal(r.Error)
	}
	checkFile(t, c.path, input)
	if r := c.send(t, "save", draft, ""); r.Error != "" {
		t.Fatal(r.Error)
	}
	reopened, err := open(c.path, c.template, c.directory)
	if err != nil {
		t.Fatal(err)
	}
	if r := reopened.send(t, "preview", string(reopened.saved), ""); r.Error != "" || !slices.Equal(r.Review, []int{3}) || !strings.Contains(r.HTML, "Writer") {
		t.Fatal("wrong saved result", r.Error)
	}
}
