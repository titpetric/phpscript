package lint

import (
	"fmt"
	"strings"

	"github.com/titpetric/phpscript/model"
)

func lintStmts(file string, prog *model.Program, out *[]Diagnostic) {
	w := &stmtWalker{file: file, prog: prog, out: out}
	w.walk(prog.Stmts)
	for _, decl := range prog.AnonClasses {
		w.lintMagicMethods(decl)
	}
}

type stmtWalker struct {
	file  string
	prog  *model.Program
	out   *[]Diagnostic
	depth int
}

func (w *stmtWalker) walk(stmts []model.Stmt) {
	for _, s := range stmts {
		switch n := s.(type) {
		case *model.Assign:
			lintChainedAssign(w.file, n, w.out)
		case *model.Global:
			w.lintGlobal(n)
		case *model.If:
			lintCondition(w.file, n.Cond, w.out)
			w.walkNested(n.Then)
			w.walkNested(n.Else)
		case *model.For:
			if n.Init != nil {
				w.walkNested([]model.Stmt{n.Init})
			}
			if n.Cond != nil {
				lintCondition(w.file, n.Cond, w.out)
			}
			if n.Post != nil {
				w.walkNested([]model.Stmt{n.Post})
			}
			w.walkNested(n.Body)
		case *model.Foreach:
			w.walkNested(n.Body)
		case *model.DoWhile:
			lintCondition(w.file, n.Cond, w.out)
			w.walkNested(n.Body)
		case *model.FuncDecl:
			if n.Class == "" && w.depth > 0 {
				*w.out = append(*w.out, Diagnostic{
					File:    w.file,
					Line:    w.prog.SourceSpans[n].Start,
					Message: fmt.Sprintf("function %s() inside a block is never declared: only top-level functions run; hoist it to the file", n.Name),
				})
			}
			w.walkNested(n.Body)
		case *model.ClassDecl:
			w.lintExtends(n)
			w.lintAbstract(n)
			w.lintMagicMethods(n)
			for _, m := range n.Methods {
				w.walkNested(m.Body)
			}
		case *model.Try:
			w.walkNested(n.Body)
			for _, c := range n.Catches {
				w.walkNested(c.Body)
			}
			w.walkNested(n.Finally)
		case *model.Switch:
			for _, c := range n.Cases {
				w.walkNested(c.Body)
			}
			w.walkNested(n.Default)
		}
	}
}

func (w *stmtWalker) walkNested(stmts []model.Stmt) {
	w.depth++
	w.walk(stmts)
	w.depth--
}

func (w *stmtWalker) lintGlobal(n *model.Global) {
	*w.out = append(*w.out, Diagnostic{
		File:    w.file,
		Line:    w.prog.SourceSpans[n].Start,
		Message: "global is a no-op: the variable stays unset; pass the collaborator as a parameter",
	})
}

func (w *stmtWalker) lintAbstract(n *model.ClassDecl) {
	if n.Abstract {
		*w.out = append(*w.out, Diagnostic{
			File:    w.file,
			Line:    w.prog.SourceSpans[n].Start,
			Message: fmt.Sprintf("abstract is a no-op: %s can be instantiated; declare an interface for the contract (docs/design.md)", n.Name),
		})
	}
	for _, m := range n.Methods {
		if !m.Abstract {
			continue
		}
		line := w.prog.SourceSpans[n].Start
		if span, ok := w.prog.SourceSpans[m]; ok {
			line = span.Start
		}
		*w.out = append(*w.out, Diagnostic{
			File:    w.file,
			Line:    line,
			Message: fmt.Sprintf("abstract method %s::%s() is a no-op: it has no body and a call returns null; declare the body (docs/design.md)", n.Name, m.Name),
		})
	}
}

func (w *stmtWalker) lintMagicMethods(n *model.ClassDecl) {
	for _, m := range n.Methods {
		if !strings.HasPrefix(m.Name, "__") {
			continue
		}
		switch strings.ToLower(m.Name) {
		case "__construct", "__invoke":
			continue
		}
		line := w.prog.SourceSpans[n].Start
		if span, ok := w.prog.SourceSpans[m]; ok {
			line = span.Start
		}
		*w.out = append(*w.out, Diagnostic{
			File: w.file,
			Line: line,
			Message: fmt.Sprintf("magic method %s::%s() is never called implicitly: only __construct and __invoke run; "+
				"declare an explicit method (docs/design.md)", n.Name, m.Name),
		})
	}
}

func (w *stmtWalker) lintExtends(n *model.ClassDecl) {
	if n.Parent == "" {
		return
	}
	*w.out = append(*w.out, Diagnostic{
		File:    w.file,
		Line:    w.prog.SourceSpans[n].Start,
		Message: fmt.Sprintf("extends is a no-op: %s inherits nothing from %s; declare the members it uses", n.Name, n.Parent),
	})
}
