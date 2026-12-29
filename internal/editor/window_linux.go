package editor

import (
	"errors"
	"fmt"
	"runtime"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/unix"
)

func window(html string, handle func(string) string, dirty func() bool) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// Look up GTK and JavaScriptCore through WebKit's dependencies only during edit.
	lib, err := purego.Dlopen("libwebkit2gtk-4.1.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return fmt.Errorf("edit requires GTK 3 and WebKitGTK 4.1: %w", err)
	}
	var (
		initCheck                           func(uintptr, uintptr) int32
		newWindow                           func(int32) uintptr
		title                               func(uintptr, string)
		size                                func(uintptr, int32, int32)
		add                                 func(uintptr, uintptr)
		show, destroy, ignore               func(uintptr)
		main, quit                          func()
		message                             func(uintptr, int32, int32, int32, string) uintptr
		runDialog                           func(uintptr) int32
		connect                             func(uintptr, string, uintptr, uintptr, uintptr, int32) uintptr
		newView                             func() uintptr
		manager, value, navigation, request func(uintptr) uintptr
		uri                                 func(uintptr) string
		register                            func(uintptr, string) int32
		load                                func(uintptr, string, uintptr)
		evaluate                            func(uintptr, string, int, uintptr, uintptr, uintptr, uintptr, uintptr)
		toString                            func(uintptr) *byte
		free                                func(*byte)
	)
	for name, fn := range map[string]any{
		"gtk_init_check":                           &initCheck,
		"gtk_window_new":                           &newWindow,
		"gtk_window_set_title":                     &title,
		"gtk_window_set_default_size":              &size,
		"gtk_container_add":                        &add,
		"gtk_widget_show_all":                      &show,
		"gtk_widget_destroy":                       &destroy,
		"gtk_main":                                 &main,
		"gtk_main_quit":                            &quit,
		"gtk_message_dialog_new":                   &message,
		"gtk_dialog_run":                           &runDialog,
		"g_signal_connect_data":                    &connect,
		"webkit_web_view_new":                      &newView,
		"webkit_web_view_get_user_content_manager": &manager,
		"webkit_user_content_manager_register_script_message_handler": &register,
		"webkit_web_view_load_html":                                   &load,
		"webkit_web_view_evaluate_javascript":                         &evaluate,
		"webkit_javascript_result_get_js_value":                       &value,
		"webkit_navigation_policy_decision_get_navigation_action":     &navigation,
		"webkit_navigation_action_get_request":                        &request,
		"webkit_uri_request_get_uri":                                  &uri,
		"webkit_policy_decision_ignore":                               &ignore,
		"jsc_value_to_string":                                         &toString,
		"g_free":                                                      &free,
	} {
		sym, err := purego.Dlsym(lib, name)
		if err != nil {
			return fmt.Errorf("edit requires WebKitGTK 4.1 version 2.40 or later: %w", err)
		}
		purego.RegisterFunc(fn, sym)
	}
	if initCheck(0, 0) == 0 {
		return errors.New("edit requires a graphical desktop session")
	}
	win := newWindow(0)
	defer destroy(win)
	title(win, "myresume")
	size(win, 1200, 800)
	view := newView()
	add(win, view)
	on := func(object uintptr, signal string, callback any) {
		connect(object, signal, purego.NewCallback(callback), 0, 0, 0)
	}
	on(win, "delete-event", func(_, _, _ uintptr) int32 {
		if dirty() {
			// GTK_DIALOG_MODAL, GTK_MESSAGE_WARNING, GTK_BUTTONS_YES_NO.
			dialog := message(win, 1, 1, 4, "Discard unsaved changes?")
			answer := runDialog(dialog)
			destroy(dialog)
			if answer != -8 { // GTK_RESPONSE_YES
				return 1
			}
		}
		quit()
		return 1 // The deferred destroy runs after gtk_main returns.
	})
	// Never expose the bridge to a page reached by following a link or dropping a file.
	on(view, "decide-policy", func(_, decision uintptr, kind int32, _ uintptr) int32 {
		if kind == 0 { // WEBKIT_POLICY_DECISION_TYPE_NAVIGATION_ACTION
			switch uri(request(navigation(decision))) {
			case "about:blank", "about:srcdoc":
				return 0
			}
		} else if kind != 1 { // WEBKIT_POLICY_DECISION_TYPE_NEW_WINDOW_ACTION
			return 0
		}
		ignore(decision)
		return 1
	})
	content := manager(view)
	on(content, "script-message-received::editor", func(_, result, _ uintptr) {
		data := toString(value(result))
		defer free(data)
		reply := handle(unix.BytePtrToString(data))
		evaluate(view, "window.receive("+reply+")", -1, 0, 0, 0, 0, 0)
	})
	if register(content, "editor") == 0 {
		return errors.New("cannot connect to the editor window")
	}
	load(view, html, 0)
	show(win)
	main()
	return nil
}
