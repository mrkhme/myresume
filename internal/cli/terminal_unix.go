//go:build unix

package cli

import (
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

func terminalMode(fd uintptr) (tty, ansi bool) {
	_, err := unix.IoctlGetWinsize(int(fd), unix.TIOCGWINSZ)
	if err != nil {
		return false, false
	}
	term := os.Getenv("TERM")
	family, _, _ := strings.Cut(term, "-")
	switch family {
	case "ansi", "xterm", "screen", "tmux", "linux", "rxvt", "alacritty", "foot", "wezterm":
		return true, true
	}
	return true, strings.HasSuffix(term, "-256color")
}
