package cli

import (
	"os"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("MYRESUME_RESUME_DEFAULT", "")
	write := func(path, data string) {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir("cv", 0700); err != nil {
		t.Fatal(err)
	}
	write("cv/config.yaml", "builds: [{name: default, template: modern, formats: [html]}]\nresume:\n  default: dev.yml\n")
	write("cv/dev.yml", "basics: {}")
	write("other.json", "{}")
	write("bad.yaml", "work: [{startDate: 2024}]")
	write("resume.yaml", "{}")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"validate", "--help"}, "--config"},
		{[]string{"validate"}, "resume.yaml"},
		{[]string{"validate", "-c", "cv/config.yaml"}, "dev.yml"},
		{[]string{"--config", "cv/config.yaml", "validate"}, "dev.yml"},
	} {
		code, out, stderr := invoke(tc.args...)
		if code != 0 || stderr != "" || !strings.Contains(out, tc.want) {
			t.Errorf("%v: %d %q %q", tc.args, code, out, stderr)
		}
	}
	t.Setenv("MYRESUME_RESUME_DEFAULT", "other.json")
	if code, out, stderr := invoke("validate", "-v"); code != 0 || !strings.Contains(out, "other.json") || !strings.Contains(stderr, "DEBUG") {
		t.Fatal(code, out, stderr)
	}
	if err := os.Remove("resume.yaml"); err != nil {
		t.Fatal(err)
	}
	write("config.yaml", "invalid: [")
	if code, out, stderr := invoke("validate", "other.json", "-q"); code != 0 || out != "" || stderr != "" {
		t.Fatal(code, out, stderr)
	}
	for _, args := range [][]string{{""}, {"a", "b"}, {"--all"}, {"-q", "bad.yaml"}, {}} {
		code, out, stderr := invoke(append([]string{"validate"}, args...)...)
		if len(args) > 0 && args[0] == "-q" && strings.Count(stderr, "work[0].startDate") != 1 {
			t.Errorf("missing or repeated field error: %q", stderr)
		}
		if code != 1 || out != "" || strings.Count(stderr, "Error:") != 1 || strings.Contains(stderr, "2024") {
			t.Errorf("%v: %d %q %q", args, code, out, stderr)
		}
	}
}

func TestValidateAll(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("MYRESUME_RESUME_DEFAULT", "")
	write := func(name, value string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("resume.yaml", "{}")
	if code, out, stderr := invoke("validate", "--all"); code != 0 || !strings.Contains(out, "resume.yaml") || stderr != "" {
		t.Fatal(code, out, stderr)
	}
	if code, _, _ := invoke("validate", "--all", "resume.yaml"); code == 0 {
		t.Fatal("unexpected success")
	}
	if err := os.MkdirAll("cv/resumes/sub", 0700); err != nil {
		t.Fatal(err)
	}
	write("cv/config.yaml", "builds: [{name: default, template: modern, formats: [html]}]\nresume:\n  default: personal.yml\npublications:\n  - slug: /a\n    resume: resumes/one.yaml\n  - slug: /b\n    resume: ../other.json")
	for _, file := range []string{"cv/personal.yml", "cv/resumes/one.yaml", "cv/resumes/sub/two.JSON", "other.json"} {
		write(file, "{}")
	}
	write("cv/resumes/ignore.md", "[")
	write("cv/ignored.json", "[")
	_ = os.Symlink("../ignored.json", "cv/resumes/link.json")
	args := []string{"validate", "--all", "-c", "cv/config.yaml"}
	code, out, stderr := invoke(args...)
	if code != 0 || stderr != "" || strings.Count(out, "valid JSON Resume") != 4 {
		t.Fatal(code, out, stderr)
	}
	previous := -1
	for _, file := range []string{"personal.yml", "one.yaml", "two.JSON", "other.json"} {
		pos := strings.Index(out, file)
		if pos <= previous {
			t.Fatal(out)
		}
		previous = pos
	}
	if code, out, stderr := invoke(append(args, "-q")...); code != 0 || out != "" || stderr != "" {
		t.Fatal(code, out, stderr)
	}
	if err := os.Remove("cv/personal.yml"); err != nil {
		t.Fatal(err)
	}
	write("cv/resumes/one.yaml", "work: secret")
	if code, out, stderr := invoke(append(args, "-q")...); code == 0 || out != "" || !strings.Contains(stderr, "personal.yml") || strings.Count(stderr, "one.yaml") != 1 || strings.Contains(stderr, "secret") {
		t.Fatal(code, out, stderr)
	}
}
