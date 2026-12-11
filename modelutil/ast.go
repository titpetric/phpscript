package modelutil

import (
	"github.com/titpetric/phpscript/model"
)

// UnwrapParenthesized returns the expression inside any explicit grouping.
func UnwrapParenthesized(e model.Expr) model.Expr {
	for {
		p, ok := e.(*model.Parenthesized)
		if !ok {
			return e
		}
		e = p.X
	}
}
