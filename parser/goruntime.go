package parser

import (
	"fmt"
	"strings"

	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/modelutil"
)

// The go runtime is the only binding area a file opts into. An `import "pkg"`
// selects it and binds go's builtin names for the rest of that file. A bare
// `make(...)` is the binding, not a name php resolves, and the call prints as
// the source wrote it. That keeps the formatter round-tripping.
//
// The binding is per file, as each import is. It wins over the enclosing
// namespace: a file that imported go's `make` meant go's. php resolves an
// imported name first, before any other. It binds the exact spelling go uses.
// The case folds php allows do not apply. A file that writes `Make()` reaches
// php.
//
// A php `use` imports a namespace as it imports any name. It installs the area
// at run time and selects no go syntax.
//
// A qualified call needs no import. It resolves in both the parser and the
// runtime: `\strlen($s)` is php's whatever the file imported, and
// `Runtime\Go\make(...)` is go's.

// isGoErrorType reports a catch type naming go's error.
func isGoErrorType(name string) bool {
	return strings.EqualFold(strings.TrimPrefix(strings.TrimSpace(name), "\\"), "error")
}

// goBound reports a bare name bound by this file's imports.
func (p *parser) goBound(name string) bool {
	return p.goRuntime && modelutil.GoBuiltin(name)
}

// atGoSlice reports a type position opening []T.
func (p *parser) atGoSlice() bool {
	if !p.goRuntime || !p.isOp("[") || !p.isOpAt(1, "]") {
		return false
	}
	return p.peek(2).kind == tIdent || p.isOpAt(2, "[") || p.isOpAt(2, "\\") || p.isOpAt(2, "*")
}

// atGoPointer reports a type position opening go's *T pointer.
func (p *parser) atGoPointer() bool {
	return p.goRuntime && p.isOp("*")
}

// atGoMake reports a make call written with a type argument.
func (p *parser) atGoMake(name string) bool {
	return name == "make" && p.isOpAt(1, "[") && p.isOpAt(2, "]")
}

// parseGoMakeArgs reads make's type, length and capacity arguments.
func (p *parser) parseGoMakeArgs() ([]model.Expr, error) {
	if err := p.eatOp("("); err != nil {
		return nil, err
	}
	mark := p.exprs.mark()
	elem, err := p.parseGoTypeArg()
	if err != nil {
		p.exprs.drop(mark)
		return nil, err
	}
	p.exprs.push(elem)
	for p.isOp(",") {
		p.next()
		if p.isOp(")") {
			break
		}
		size, err := p.parseExpr()
		if err != nil {
			p.exprs.drop(mark)
			return nil, err
		}
		p.exprs.push(size)
	}
	return p.exprs.take(mark), p.eatOp(")")
}

// parseGoTypeArg reads a type spelling as a value and a formatter source.
func (p *parser) parseGoTypeArg() (model.Expr, error) {
	dims := ""
	for p.isOp("[") && p.isOpAt(1, "]") {
		p.next()
		p.next()
		dims += "[]"
	}
	name, absolute, err := p.parseQualifiedName(true)
	if err != nil {
		return nil, fmt.Errorf("line %d: %s: %w", p.cur().line, modelutil.GoNamespace+`\make`, err)
	}
	// `make([]http.Request, 2)` takes the type an import enumerated, where the
	// element is the type and not the package. See goimport.go.
	if full, source, ok := p.goMember(name); ok {
		return p.newStringLit(dims+full, dims+source), nil
	}
	qualified := name
	if !modelutil.GoType(name) {
		qualified = p.qualify(name, absolute)
	}
	return p.newStringLit(dims+qualified, dims+name), nil
}

// goFold folds a builtin type conversion applied to a literal, leaving a value php must read to the binding.
func (p *parser) goFold(name string, args []model.Expr) (model.Expr, bool) {
	if len(args) != 1 || !modelutil.GoType(name) {
		return nil, false
	}
	value, ok := goLitValue(args[0])
	if !ok {
		return nil, false
	}
	folded, ok := modelutil.GoFold(name, value)
	if !ok {
		return nil, false
	}
	// A conversion that changed nothing keeps the node, with the source
	// spelling a string literal holds.
	if lit, isLit := args[0].(*model.Lit); isLit && folded == lit.Value {
		return lit, true
	}
	// The value alone would print as php's own width. The literal keeps the
	// call the formatter prints back.
	lit := p.newLit(folded)
	lit.Raw = fmt.Sprintf("%s(%v)", name, folded)
	return lit, true
}

// goLitValue reads a literal argument's value, folding a unary minus into it.
func goLitValue(arg model.Expr) (any, bool) {
	switch n := modelutil.UnwrapParenthesized(arg).(type) {
	case *model.Lit:
		return n.Value, true
	case *model.Unary:
		if n.Op != "-" || n.Postfix {
			return nil, false
		}
		lit, ok := modelutil.UnwrapParenthesized(n.X).(*model.Lit)
		if !ok {
			return nil, false
		}
		switch v := lit.Value.(type) {
		case int64:
			return -v, true
		case float64:
			return -v, true
		}
	}
	return nil, false
}

// atGoSliceLit reports a typed slice literal in a go runtime file.
func (p *parser) atGoSliceLit() bool {
	return p.goRuntime && p.goSliceLitAhead()
}

// goSliceLitAhead reports a typed slice literal opening next.
func (p *parser) goSliceLitAhead() bool {
	if !p.isOp("[") || !p.isOpAt(1, "]") {
		return false
	}
	i := 0
	for p.isOpAt(i, "[") && p.isOpAt(i+1, "]") {
		i += 2
	}
	if p.isOpAt(i, "{") {
		return true
	}
	end, ok := p.goTypeEnd(i)
	return ok && p.isOpAt(end, "{")
}

// goMapLitAhead reports a typed map literal after its map name.
func (p *parser) goMapLitAhead() bool {
	if !p.isOp("[") {
		return false
	}
	keyEnd, ok := p.bracketEnd(0)
	if !ok {
		return false
	}
	typeEnd, ok := p.goTypeEnd(keyEnd)
	return ok && p.isOpAt(typeEnd, "{")
}

// goTypeEnd returns the index after one type spelling at i.
func (p *parser) goTypeEnd(i int) (int, bool) {
	for p.isOpAt(i, "[") && p.isOpAt(i+1, "]") {
		i += 2
	}
	tok := p.peek(i)
	if tok.kind != tIdent {
		return i, false
	}
	if tok.val == "map" && p.isOpAt(i+1, "[") {
		end, ok := p.bracketEnd(i + 1)
		if !ok {
			return i, false
		}
		return p.goTypeEnd(end)
	}
	i++
	for p.isOpAt(i, ".") || p.isOpAt(i, "\\") {
		i++
		if p.peek(i).kind != tIdent {
			return i, false
		}
		i++
	}
	return i, true
}

// bracketEnd reads the bracket at i and answers the index after it.
func (p *parser) bracketEnd(i int) (int, bool) {
	depth := 0
	for ; ; i++ {
		tok := p.peek(i)
		if tok.kind == tEOF {
			return i, false
		}
		if tok.kind != tOp {
			continue
		}
		switch tok.val {
		case "[":
			depth++
		case "]":
			depth--
			if depth == 0 {
				return i + 1, true
			}
		}
	}
}

// parseGoListLiteral reads `[a, b]` as a slice, or `[]T{...}` as a typed one.
func (p *parser) parseGoListLiteral() (model.Expr, error) {
	if p.atGoSliceLit() {
		return p.parseGoSliceLit()
	}
	if err := p.eatOp("["); err != nil {
		return nil, err
	}
	items, err := p.parseGoLitItems("]", false, "")
	if err != nil {
		return nil, err
	}
	return &model.GoLit{Items: items}, p.eatOp("]")
}

// parseGoSliceLit reads the type a slice literal names and its entries.
func (p *parser) parseGoSliceLit() (model.Expr, error) {
	dims := ""
	for p.isOp("[") && p.isOpAt(1, "]") {
		p.next()
		p.next()
		dims += "[]"
	}
	if p.isOp("{") {
		return p.parseGoInferredDims(dims)
	}
	typ, err := p.parseGoLitType()
	if err != nil {
		return nil, err
	}
	if err := p.eatOp("{"); err != nil {
		return nil, err
	}
	litType := dims + typ
	items, err := p.parseGoLitItems("}", false, strings.TrimPrefix(litType, "[]"))
	if err != nil {
		return nil, err
	}
	return &model.GoLit{ValType: litType, Items: items}, p.eatOp("}")
}

// parseGoInferredDims reads `[][]{...}` and infers the base type from values.
func (p *parser) parseGoInferredDims(dims string) (model.Expr, error) {
	if err := p.eatOp("{"); err != nil {
		return nil, err
	}
	items, err := p.parseGoInferredItems("}", len(dims)/2)
	if err != nil {
		return nil, err
	}
	return &model.GoLit{ValType: dims, Items: items}, p.eatOp("}")
}

// parseGoInferredItems reads entries depth levels from the base type.
func (p *parser) parseGoInferredItems(closeOp string, depth int) ([]model.ArrayItem, error) {
	items := make([]model.ArrayItem, 0, 4)
	for !p.isOp(closeOp) {
		var value model.Expr
		if depth > 1 && p.isOp("{") {
			if err := p.eatOp("{"); err != nil {
				return nil, err
			}
			inner, err := p.parseGoInferredItems("}", depth-1)
			if err != nil {
				return nil, err
			}
			value = &model.GoLit{ValType: strings.Repeat("[]", depth-1), Items: inner}
			if err := p.eatOp("}"); err != nil {
				return nil, err
			}
		} else {
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			value = expr
		}
		items = append(items, model.ArrayItem{Val: value})
		if p.isOp(",") {
			p.next()
			continue
		}
		break
	}
	return items, nil
}

// parseGoMapLiteral reads `{key: value}` as a map with inferred types.
func (p *parser) parseGoMapLiteral() (model.Expr, error) {
	if err := p.eatOp("{"); err != nil {
		return nil, err
	}
	items, err := p.parseGoLitItems("}", true, "")
	if err != nil {
		return nil, err
	}
	return &model.GoLit{Map: true, Items: items}, p.eatOp("}")
}

// parseGoMapTyped reads `map[K]V{...}` after the `map` keyword.
func (p *parser) parseGoMapTyped() (model.Expr, error) {
	if err := p.eatOp("["); err != nil {
		return nil, err
	}
	key, err := p.parseGoLitType()
	if err != nil {
		return nil, err
	}
	if err := p.eatOp("]"); err != nil {
		return nil, err
	}
	val, err := p.parseGoLitType()
	if err != nil {
		return nil, err
	}
	if err := p.eatOp("{"); err != nil {
		return nil, err
	}
	items, err := p.parseGoLitItems("}", true, val)
	if err != nil {
		return nil, err
	}
	return &model.GoLit{Map: true, KeyType: key, ValType: val, Items: items}, p.eatOp("}")
}

// parseGoLitType reads the name, [] nesting or map[K]V a literal names.
func (p *parser) parseGoLitType() (string, error) {
	dims := ""
	for p.isOp("[") && p.isOpAt(1, "]") {
		p.next()
		p.next()
		dims += "[]"
	}
	if tok := p.peek(0); tok.kind == tIdent && tok.val == "map" && p.isOpAt(1, "[") {
		p.next()
		p.next()
		key, err := p.parseGoLitType()
		if err != nil {
			return "", err
		}
		if err := p.eatOp("]"); err != nil {
			return "", err
		}
		val, err := p.parseGoLitType()
		if err != nil {
			return "", err
		}
		return dims + "map[" + key + "]" + val, nil
	}
	name, absolute, err := p.parseQualifiedName(true)
	if err != nil {
		return "", err
	}
	if full, _, ok := p.goMember(name); ok {
		return dims + full, nil
	}
	if modelutil.GoType(name) {
		return dims + name, nil
	}
	return dims + p.qualify(name, absolute), nil
}

// parseGoLitItems reads the entries of a go literal up to closeOp.
func (p *parser) parseGoLitItems(closeOp string, mapForm bool, elemType string) ([]model.ArrayItem, error) {
	items := make([]model.ArrayItem, 0, 4)
	for !p.isOp(closeOp) {
		first, err := p.parseGoLitValue(elemType, mapForm)
		if err != nil {
			return nil, err
		}
		item := model.ArrayItem{Val: first}
		if p.isOp(":") {
			if !mapForm {
				return nil, fmt.Errorf("line %d: a slice literal takes values and no keys", p.cur().line)
			}
			p.next()
			val, err := p.parseGoLitValue(elemType, false)
			if err != nil {
				return nil, err
			}
			item = model.ArrayItem{Key: first, Val: val}
		} else if mapForm {
			return nil, fmt.Errorf("line %d: a map literal entry reads key: value", p.cur().line)
		}
		items = append(items, item)
		if p.isOp(",") {
			p.next()
			continue
		}
		break
	}
	return items, nil
}

// parseGoLitValue reads one entry, eliding elemType at a braced one.
func (p *parser) parseGoLitValue(elemType string, isKey bool) (model.Expr, error) {
	if isKey || elemType == "" || !p.isOp("{") {
		return p.parseExpr()
	}
	return p.parseGoElided(elemType)
}

// parseGoElided reads `{...}` with an element type it does not repeat.
func (p *parser) parseGoElided(elemType string) (model.Expr, error) {
	line := p.cur().line
	if err := p.eatOp("{"); err != nil {
		return nil, err
	}
	if elem, ok := strings.CutPrefix(elemType, "[]"); ok {
		items, err := p.parseGoLitItems("}", false, elem)
		if err != nil {
			return nil, err
		}
		return &model.GoLit{ValType: elemType, Items: items}, p.eatOp("}")
	}
	if keyName, valName, ok := splitGoLitMap(elemType); ok {
		items, err := p.parseGoLitItems("}", true, valName)
		if err != nil {
			return nil, err
		}
		return &model.GoLit{Map: true, KeyType: keyName, ValType: valName, Items: items}, p.eatOp("}")
	}
	return nil, fmt.Errorf("line %d: a braced entry needs a slice or map element type, and %s is neither", line, elemType)
}

// splitGoLitMap answers a map[K]V spelling's key and value types.
func splitGoLitMap(name string) (keyName, valName string, ok bool) {
	rest, ok := strings.CutPrefix(name, "map[")
	if !ok {
		return "", "", false
	}
	depth := 1
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 && i+1 < len(rest) {
				return rest[:i], rest[i+1:], true
			}
		}
	}
	return "", "", false
}
