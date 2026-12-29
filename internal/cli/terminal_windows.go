package cli

import "golang.org/x/sys/windows"

func terminalMode(fd uintptr) (tty, ansi bool) {
	var mode uint32
	if windows.GetConsoleMode(windows.Handle(fd), &mode) != nil {
		return false, false
	}
	const required = windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	return true, mode&required == required
}
