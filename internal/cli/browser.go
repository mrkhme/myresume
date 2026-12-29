package cli

import (
	"net"
	"net/url"
	"os/exec"
	"runtime"
	"time"

	"github.com/mrkhme/myresume/internal/config"
	"github.com/mrkhme/myresume/internal/server"
)

func browserURL(addr *net.TCPAddr, pubs []config.Publication) string {
	now := time.Now()
	var path string
	for _, p := range pubs {
		if server.Expired(p.ExpiresAt, now) {
			continue
		}
		if path == "" || p.Path == "/" {
			path = p.Path
		}
	}
	if path == "" {
		return ""
	}
	host := *addr
	if host.IP.IsUnspecified() {
		if host.IP.To4() != nil {
			host.IP = net.IPv4(127, 0, 0, 1)
		} else {
			host.IP = net.IPv6loopback
		}
	}
	u := url.URL{Scheme: "http", Host: host.String(), Path: path}
	return u.String()
}

func browserCommand(platform, target string) *exec.Cmd {
	switch platform {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case "darwin":
		return exec.Command("open", target)
	default:
		return exec.Command("xdg-open", target)
	}
}

func openBrowser(target string) error {
	return browserCommand(runtime.GOOS, target).Run()
}
