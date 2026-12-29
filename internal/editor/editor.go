// Package editor hosts an offline CV editor in the system webview.
package editor

import (
	"crypto/rand"
	_ "embed"
	"strings"
)

//go:embed editor.html
var page string

func Run(path, template, directory string) error {
	c, err := open(path, template, directory)
	if err != nil {
		return err
	}
	// Native bindings can outlive the original page on navigation.
	token := rand.Text()
	return window(strings.Replace(page, "__SESSION__", token, 1), func(raw string) string {
		if request, ok := strings.CutPrefix(raw, token); ok {
			return c.handle(request)
		}
		return "{}"
	}, c.dirty)
}
