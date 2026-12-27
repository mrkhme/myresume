package cli

import (
	"net"
	"os"
	"strings"
	"testing"
)

func TestServe(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("MYRESUME_SERVER_PORT", "8081")
	t.Setenv("MYRESUME_SERVER_HOST", "127.0.0.1")
	if err := os.WriteFile("config.yaml", []byte("server: {port: 8082}\npublications: []"), 0600); err != nil {
		t.Fatal(err)
	}
	// An occupied port lets us verify the selected address without starting a server.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"serve", "--port", "0"}, "server.port"},
		{[]string{"serve", "--port", "65536"}, "server.port"},
		{[]string{"serve", "extra"}, "extra"},
		{[]string{"serve", "--watch", "--port", port}, ln.Addr().String()},
	} {
		code, out, diag := invoke(tc.args...)
		if code == 0 || out != "" || !strings.Contains(diag, tc.want) {
			t.Errorf("%v: %d %q %q", tc.args, code, out, diag)
		}
	}
	code, out, diag := invoke("serve", "--help")
	if code != 0 || !strings.Contains(out, "--port") || !strings.Contains(out, "--watch") || diag != "" {
		t.Errorf("%d %q %q", code, out, diag)
	}
}
