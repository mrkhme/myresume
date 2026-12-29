package editor

import (
	"errors"
	"runtime"
	"structs"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// AppKit needs the initial process thread, before main starts.
func init() { runtime.LockOSThread() }

func window(html string, handle func(string) string, dirty func() bool) error {
	for _, name := range []string{"CoreGraphics", "AppKit", "WebKit"} {
		if _, err := purego.Dlopen("/System/Library/Frameworks/"+name+".framework/"+name, purego.RTLD_GLOBAL|purego.RTLD_LAZY); err != nil {
			return err
		}
	}
	var session func() objc.ID
	purego.RegisterLibFunc(&session, purego.RTLD_DEFAULT, "CGSessionCopyCurrentDictionary")
	sel := objc.RegisterName
	display := session()
	if display == 0 {
		return errors.New("edit requires a macOS graphical session")
	}
	display.Send(sel("release"))

	class := func(name string) objc.ID { return objc.ID(objc.GetClass(name)) }
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	str := func(s string) objc.ID { return class("NSString").Send(sel("stringWithUTF8String:"), s) }
	app := class("NSApplication").Send(sel("sharedApplication"))
	app.Send(sel("setActivationPolicy:"), 0)
	frame := struct {
		_                   structs.HostLayout
		x, y, width, height float64
	}{width: 1120, height: 740}
	win := class("NSWindow").Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"), frame, 15, 2, false)
	cfg := class("WKWebViewConfiguration").Send(sel("new"))
	cfg.Send(sel("setWebsiteDataStore:"), class("WKWebsiteDataStore").Send(sel("nonPersistentDataStore")))
	view := class("WKWebView").Send(sel("alloc")).Send(sel("initWithFrame:configuration:"), frame, cfg)
	if win == 0 || view == 0 {
		return errors.New("could not create macOS editor window")
	}

	confirm := func() bool {
		if !dirty() {
			return true
		}
		alert := class("NSAlert").Send(sel("new"))
		defer alert.Send(sel("release"))
		alert.Send(sel("setMessageText:"), str("Discard unsaved changes?"))
		alert.Send(sel("addButtonWithTitle:"), str("Cancel"))
		alert.Send(sel("addButtonWithTitle:"), str("Discard"))
		return alert.Send(sel("runModal")) == 1001
	}
	message := func(_ objc.ID, _ objc.SEL, _ objc.ID, msg objc.ID) {
		source := msg.Send(sel("frameInfo"))
		body := msg.Send(sel("body"))
		if !objc.Send[bool](source, sel("isMainFrame")) || !objc.Send[bool](body, sel("isKindOfClass:"), class("NSString")) {
			return
		}
		url := source.Send(sel("request")).Send(sel("URL")).Send(sel("absoluteString"))
		if !objc.Send[bool](url, sel("isEqualToString:"), str("about:blank")) {
			return
		}
		reply := handle(objc.Send[string](body, sel("UTF8String")))
		view.Send(sel("evaluateJavaScript:completionHandler:"), str("window.receive("+reply+")"), 0)
	}
	delegateClass, err := objc.RegisterClass("MyResumeDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("userContentController:didReceiveScriptMessage:"), Fn: message},
		{Cmd: sel("windowShouldClose:"), Fn: func(objc.ID, objc.SEL, objc.ID) bool { return confirm() }},
		{Cmd: sel("windowWillClose:"), Fn: func(objc.ID, objc.SEL, objc.ID) { app.Send(sel("stop:"), 0) }},
		{Cmd: sel("applicationShouldTerminate:"), Fn: func(objc.ID, objc.SEL, objc.ID) uint {
			if confirm() {
				return 1
			}
			return 0
		}},
	})
	if err != nil {
		return err
	}
	delegate := objc.ID(delegateClass).Send(sel("new"))
	app.Send(sel("setDelegate:"), delegate)
	win.Send(sel("setDelegate:"), delegate)
	cfg.Send(sel("userContentController")).Send(sel("addScriptMessageHandler:name:"), delegate, str("editor"))

	// AppKit routes standard keyboard shortcuts through the menu.
	menu := class("NSMenu").Send(sel("new"))
	submenu := func(title string, entries [][3]string) {
		add := sel("addItemWithTitle:action:keyEquivalent:")
		item := menu.Send(add, str(title), 0, str(""))
		sub := class("NSMenu").Send(sel("alloc")).Send(sel("initWithTitle:"), str(title))
		item.Send(sel("setSubmenu:"), sub)
		for _, entry := range entries {
			sub.Send(add, str(entry[0]), sel(entry[1]), str(entry[2]))
		}
	}
	submenu("myresume", [][3]string{
		{"Close", "performClose:", "w"},
		{"Quit myresume", "terminate:", "q"},
	})
	submenu("Edit", [][3]string{
		{"Undo", "undo:", "z"},
		{"Redo", "redo:", "Z"},
		{"Cut", "cut:", "x"},
		{"Copy", "copy:", "c"},
		{"Paste", "paste:", "v"},
		{"Select All", "selectAll:", "a"},
	})
	app.Send(sel("setMainMenu:"), menu)
	win.Send(sel("setTitle:"), str("myresume"))
	win.Send(sel("setContentView:"), view)
	base := class("NSURL").Send(sel("URLWithString:"), str("about:blank"))
	view.Send(sel("loadHTMLString:baseURL:"), str(html), base)
	win.Send(sel("center"))
	win.Send(sel("makeKeyAndOrderFront:"), 0)
	app.Send(sel("activateIgnoringOtherApps:"), true)
	app.Send(sel("run"))
	return nil
}
