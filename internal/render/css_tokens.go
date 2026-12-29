package render

import (
	"bytes"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// The lexer retains raw CSS escapes, including optional whitespace after a hex code.
var cssEscape = regexp.MustCompile(`\\(?:[0-9a-fA-F]{1,6}(?:\r\n|[ \t\n\r\f])?|\r\n|(?s:.))`)

func unescapeCSS(s string) string {
	return cssEscape.ReplaceAllStringFunc(s, func(escape string) string {
		value := escape[1:]
		if strings.ContainsAny(value[:1], "\r\n\f") {
			return ""
		}
		if n, err := strconv.ParseUint(strings.TrimRight(value, " \t\r\n\f"), 16, 24); err == nil {
			return string(rune(n))
		}
		return value
	})
}

func rewriteCSS(data []byte, resolve func(string) (string, error)) ([]byte, error) {
	input := parse.NewInputBytes(data)
	defer input.Restore()
	lexer := css.NewLexer(input)
	var out bytes.Buffer
	for {
		kind, token := lexer.Next()
		switch kind {
		case css.ErrorToken:
			if err := lexer.Err(); err != io.EOF {
				return nil, err
			}
			return out.Bytes(), nil
		case css.AtKeywordToken:
			if strings.EqualFold(unescapeCSS(string(token)), "@import") {
				return nil, errors.New("CSS @import is not supported")
			}
		case css.FunctionToken:
			// Hex-escaped URL names are lexed as generic functions.
			if !strings.EqualFold(unescapeCSS(string(token)), "url(") {
				break
			}
			start := input.Offset() - len(token)
			for {
				next, _ := lexer.Next()
				if next == css.RightParenthesisToken {
					break
				}
				if next == css.ErrorToken || next == css.BadStringToken || next == css.BadURLToken {
					return nil, errors.New("invalid CSS url()")
				}
			}
			token = data[start:input.Offset()]
			fallthrough
		case css.URLToken:
			_, arg, _ := strings.Cut(string(token), "(")
			arg, ok := strings.CutSuffix(arg, ")")
			arg = strings.Trim(arg, " \t\r\n\f")
			if !ok || arg == "" {
				return nil, errors.New("invalid CSS url()")
			}
			if arg[0] == '\'' || arg[0] == '"' {
				if len(arg) < 2 || arg[len(arg)-1] != arg[0] {
					return nil, errors.New("invalid quoted CSS url()")
				}
				arg = arg[1 : len(arg)-1]
			}
			name := unescapeCSS(arg)
			if strings.HasPrefix(name, "#") || len(name) >= 5 && strings.EqualFold(name[:5], "data:") {
				break
			}
			replacement, err := resolve(name)
			if err != nil {
				return nil, err
			}
			out.WriteString("url(" + replacement + ")")
			continue
		case css.BadURLToken:
			return nil, errors.New("invalid CSS url()")
		}
		out.Write(token)
	}
}
