package render

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCSSAssets(t *testing.T) {
	dir := t.TempDir()
	const unchanged = `/* url(mist.png) */ a:before{content:"url(mist.png)";mask:url(#my-id);background:URL( 'data:image/png;base64,AA==' )}`
	for _, tc := range []struct{ ext, kind, data string }{
		{"woff2", "font/woff2", "wOF2abc"},
		{"woff", "font/woff", "wOFFabc"},
		{"ttf", "font/ttf", "\x00\x01\x00\x00abc"},
		{"otf", "font/otf", "OTTOabc"},
		{"png", "image/png", "\x89PNG\r\n\x1a\nabc"},
		{"jpeg", "image/jpeg", "\xff\xd8\xffabc"},
		{"gif", "image/gif", "GIF89aabc"},
		{"webp", "image/webp", "RIFF1234WEBPVP8 abc"},
	} {
		name := "my file." + tc.ext
		put(t, filepath.Join(dir, name), tc.data)
		css := unchanged + `a{src:url("../` + name + `"), URL('../my%20file.` + tc.ext + `'),u\72l(../my\ file.` + tc.ext + `)}`
		put(t, filepath.Join(dir, "css", "style.css"), css)
		s := Snapshot{TemplatePath: filepath.Join(dir, "index.html")}
		got, err := s.stylesheet("css/style.css")
		if err != nil {
			t.Fatal(tc.ext, err)
		}
		body, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(string(got), "data:text/css;base64,"))
		want := "url(data:" + tc.kind + ";base64," + base64.StdEncoding.EncodeToString([]byte(tc.data)) + ")"
		if err != nil || !strings.HasPrefix(string(body), unchanged) || strings.Count(string(body), want) != 3 {
			t.Fatal(tc.ext, string(body), err)
		}
	}
}

func TestCSSBoundary(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "own")
	put(t, filepath.Join(root, "index.html"), `<link href="{{style "web.css"}}">`)
	put(t, filepath.Join(dir, "outside.gif"), "GIF89asecret")
	put(t, filepath.Join(root, "bad.ttf"), "private text")
	put(t, filepath.Join(root, "bad.png"), "GIF89awrong")
	put(t, filepath.Join(root, "hidden.gif"), "GIF89asecret")
	check := func(t *testing.T, css string) {
		t.Helper()
		put(t, filepath.Join(root, "web.css"), css)
		_, err := PrepareHTML("own", dir, "", nil)
		if err == nil || !strings.Contains(err.Error(), "web.css") || strings.Contains(err.Error(), "private text") {
			t.Errorf("expected safe stylesheet error for %q, got %v", css, err)
		}
	}
	for _, ref := range []string{"missing.gif", "bad.ttf", "bad.png", "../outside.gif", "%2e%2e/outside.gif", "//host/img.png", "/hidden.gif", "C:/hidden.gif", "https://host/image.png", "file:///test", "a%2fb.gif", "%5chidden.gif", "%00bad", "%XZ", "."} {
		check(t, `body{background:url("`+ref+`")}`)
	}
	for _, css := range []string{`@import "web.css"`, `@ImPoRt url(web.css);`, `@\69mport 'web.css';`, `a{src:url(\\host\share\img.png)}`, `a{src:url(hi`, `a{src:url(bad name.gif)}`} {
		check(t, css)
	}
	t.Run("symlink", func(t *testing.T) {
		if err := os.Symlink(filepath.Join(dir, "outside.gif"), filepath.Join(root, "alias.gif")); err != nil {
			t.Skip(err)
		}
		check(t, "a{src:url(alias.gif)}")
	})
}

func TestPrintCSS(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "own", "index.html"), "screen")
	put(t, filepath.Join(dir, "own", "print.html"), `<link href="{{style "print.css"}}">`)
	put(t, filepath.Join(dir, "own", "print.css"), "@font-face{src:url(print.ttf)}")
	if _, err := PrepareBuild("own", dir, "", nil, []string{"html"}); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareBuild("own", dir, "", nil, []string{"pdf"}); err == nil || !strings.Contains(err.Error(), "print.ttf") {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "own", "print.ttf"), "\x00\x01\x00\x00font")
	got, err := Prepare("own", dir, "", nil)
	if err != nil || string(got.HTML) != "screen" || !bytes.Contains(got.Print, []byte("data:text/css;base64,")) || len(got.CSSFiles) != 2 {
		t.Fatal(err, string(got.Print))
	}
}
