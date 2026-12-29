package editor

import (
	"errors"
	"os"
	"path/filepath"
	"unsafe"

	webview "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

func window(html string, handle func(string) string, dirty func() bool) error {
	user := windows.NewLazySystemDLL("user32.dll")
	station, _, _ := user.NewProc("GetProcessWindowStation").Call()
	var flags [3]uint32 // USEROBJECTFLAGS
	var needed uint32
	ok, _, _ := user.NewProc("GetUserObjectInformationW").Call(station, 1,
		uintptr(unsafe.Pointer(&flags)), unsafe.Sizeof(flags), uintptr(unsafe.Pointer(&needed)))
	if ok == 0 || flags[2]&1 == 0 { // WS_VISIBLE
		return errors.New("edit requires a graphical desktop session")
	}
	// Exclude DLLs in the workspace from the runtime loader's search path.
	if err := windows.SetDefaultDllDirectories(windows.LOAD_LIBRARY_SEARCH_SYSTEM32); err != nil {
		return err
	}
	if version, err := webviewloader.GetInstalledVersion(); err != nil || version == "" {
		return errors.New("edit requires the Microsoft Edge WebView2 Runtime")
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	view := webview.NewWithOptions(webview.WebViewOptions{
		DataPath:      filepath.Join(cache, "myresume", "WebView2"),
		AutoFocus:     true,
		WindowOptions: webview.WindowOptions{Title: "myresume", Width: 1200, Height: 800, Center: true},
	})
	if view == nil {
		return errors.New("cannot open the WebView2 editor window")
	}
	defer view.Destroy()
	if err := view.Bind("editorRequest", handle); err != nil {
		return err
	}
	controls := windows.NewLazySystemDLL("comctl32.dll")
	next := controls.NewProc("DefSubclassProc")
	proc := windows.NewCallback(func(hwnd, msg, wp, lp, id, data uintptr) uintptr {
		if msg == 0x10 && dirty() { // WM_CLOSE
			text, _ := windows.UTF16PtrFromString("Discard unsaved changes?")
			title, _ := windows.UTF16PtrFromString("myresume")
			answer, _ := windows.MessageBox(windows.HWND(hwnd), text, title, windows.MB_YESNO|windows.MB_DEFBUTTON2|windows.MB_ICONWARNING)
			if answer != 6 {
				return 0
			}
		}
		result, _, _ := next.Call(hwnd, msg, wp, lp)
		return result
	})
	if ok, _, _ := controls.NewProc("SetWindowSubclass").Call(uintptr(view.Window()), proc, 1, 0); ok == 0 {
		return errors.New("cannot install editor close handler")
	}
	view.SetHtml(html)
	view.Run()
	return nil
}
