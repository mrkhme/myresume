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
	write("cv/config.yaml", "resume:\n  default: dev.yml\n")
	write("cv/dev.yml", "basics: {}")
	write("other.json", "{}")
	write("bad.yaml", "work: [{startDate: 2024}]")
	write("master-resume.yaml", "{}")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"validate", "--help"}, "--config"},
		{[]string{"validate"}, "master-resume.yaml"},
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
	if err := os.Remove("master-resume.yaml"); err != nil {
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
