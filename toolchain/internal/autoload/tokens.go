package autoload

import (
	"strings"

	"github.com/titpetric/phpscript/parser"
)

type token struct {
	id   int
	text string
}

func tokens(src string) []token {
	var out []token
	for _, value := range parser.TokenGetAll(src) {
		switch tok := value.(type) {
		case []any:
			if len(tok) >= 2 {
				id, _ := tok[0].(int64)
				text, _ := tok[1].(string)
				out = append(out, token{id: int(id), text: text})
			}
		case string:
			out = append(out, token{text: tok})
		}
	}
	return out
}

func isName(tok token) bool {
	return tok.id == parser.T_STRING
}

func skipSpace(toks []token, i int) int {
	for i < len(toks) && strings.TrimSpace(toks[i].text) == "" {
		i++
	}
	return i
}

func qualified(toks []token, i int) (string, bool) {
	i = skipSpace(toks, i)
	if i >= len(toks) || !isName(toks[i]) {
		return "", false
	}
	parts := []string{toks[i].text}
	for {
		i = skipSpace(toks, i+1)
		if i >= len(toks) || toks[i].text != "\\" {
			break
		}
		i = skipSpace(toks, i+1)
		if i >= len(toks) || !isName(toks[i]) {
			break
		}
		parts = append(parts, toks[i].text)
	}
	return strings.Join(parts, "\\"), true
}
