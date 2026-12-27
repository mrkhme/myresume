package render

import (
	"bytes"
	"html"
	"html/template"
	"net/url"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// Goldmark's default renderer suppresses raw HTML. Restrict its URL-producing
// nodes further so a CV cannot request resources when the page is opened.
var markdownParser = goldmark.New(goldmark.WithRendererOptions(
	renderer.WithNodeRenderers(util.Prioritized(markdownLinks{}, 100)),
))

type markdownLinks struct{}

func (markdownLinks) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindLink, renderLink)
	reg.Register(ast.KindAutoLink, renderLink)
	reg.Register(ast.KindImage, func(util.BufWriter, []byte, ast.Node, bool) (ast.WalkStatus, error) {
		return ast.WalkContinue, nil // only the caption
	})
}

func renderLink(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	var href string
	switch n := node.(type) {
	case *ast.Link:
		href = string(n.Destination)
	case *ast.AutoLink:
		href = string(n.URL(source))
	}
	u, err := url.Parse(href)
	if err == nil && u.Scheme == "https" && u.Hostname() != "" {
		if entering {
			w.WriteString(`<a href="` + html.EscapeString(u.String()) + `">`)
		} else {
			w.WriteString("</a>")
		}
	}
	if n, ok := node.(*ast.AutoLink); ok && entering {
		w.WriteString(html.EscapeString(string(n.Label(source))))
	}
	return ast.WalkContinue, nil
}

func markdown(text string) (template.HTML, error) {
	var out bytes.Buffer
	if err := markdownParser.Convert([]byte(text), &out); err != nil {
		return "", err
	}
	return template.HTML(out.String()), nil
}
