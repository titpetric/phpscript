package runner

import (
	"io"

	"github.com/titpetric/phpscript/model"
)

// This file is how more than one goroutine reaches PHP.
//
// A Runtime covers one execution: its frames, its compiled-expression memo, its
// Go method cache, its output and its statics are all unguarded. A script runs
// one program on one goroutine. Sharing a runtime across goroutines is no race
// to reason about, only a concurrent map write.
//
// A fork is a second Runtime with the same symbols and the same caches. Its
// frames, output and statics start empty. Where a VM with threads would keep a
// stack per thread and index it by thread id, this keeps a whole runtime per
// worker and indexes it by the handle the worker holds: a Go program cannot
// read a goroutine id without parsing a stack trace, which costs around four
// microseconds. The frames are only one of the six things a split must cover.
//
// A fork holds nothing a program wrote: globals, statics, constants a script
// defined, output. It holds host-installed symbols and the tree's declarations.
// This is sound: a phpscript function depends only on its arguments. There is
// no `global` statement (docs/design.md), and request state exists only when a
// host seeds it. Two forks running the same declaration answer the same thing.

// Fork returns a runtime that runs the same symbols as this one, writes to w
// and shares its parse and bytecode caches. It holds no part of an execution
// and runs safely on a separate goroutine. It installs the whole standard
// library; a Pool forks per worker and not per request. The file comment above
// is the arrangement.
func (rt *Runtime) Fork(w io.Writer) *Runtime {
	child := newRuntime(w, rt.opts)
	child.flat = rt.flat
	child.classMap = rt.classMap
	child.includeCache = rt.includeCache
	child.exprCache = rt.exprCache
	child.include = rt.include
	child.includePath = rt.includePath
	child.observers = rt.observers
	child.errorHandler = rt.errorHandler
	child.Env = rt.Env
	child.SetContext(rt.host)

	// The bindings, installed and not copied.
	//
	// A binding is almost always a closure over the runtime that registered
	// it: header() reads that runtime's request, and ignore_user_abort sets
	// that runtime's flag. A copied entry would then read and write the parent
	// from inside the child. The host says how to install the bindings; the
	// child gets its own.
	//
	// Fork copies the entries first all the same, for a host that registered a
	// stateless function by hand and set no preparer; the install overwrites
	// every name it covers.
	for name, entry := range rt.funcs {
		if _, user := rt.userFns[name]; user {
			// A PHP declaration is a closure over the runtime that hoisted it.
			// They come back below, hoisted onto the child from the same AST.
			continue
		}
		child.funcs[name] = entry
	}
	copyEntries(child.constructors, rt.constructors)
	for name, class := range rt.classes {
		child.classes[name] = class
	}
	for name, decl := range rt.interfaces {
		child.interfaces[name] = decl
	}
	// The constants a host froze, excluding the ones a script defined.
	// FreezeStdlib lets a host distinguish the two; a fork that omits it takes
	// the whole table as the host's. That is the table a fork taken before any
	// script ran holds anyway.
	source := rt.frozenConsts
	if source == nil {
		source = rt.constants
	}
	for name, value := range source {
		child.constants[name] = value
	}
	if rt.prepare != nil {
		child.prepare = rt.prepare
		rt.prepare(child)
	}
	// The child installs everything the parent imported: a worker answers the same names and constants.
	for area := range rt.imported {
		child.UseNamespace(area)
	}
	child.FreezeStdlib()

	// The autoloaders, the sole piece of script state a fork does hold. They
	// turn a name into a declaration. A fork exists to run the same symbols.
	// Lacking autoloaders, a class the parent had not needed yet is
	// unresolvable on the child. A handler that names one first answers 500,
	// where the same line at script level works. Parent and child share what
	// they capture - composer's ClassLoader is an object - and read it as a
	// handler reads `$this`. The call itself runs on the child, because Runtime.autoload
	// resolves the callable against the runtime doing the autoloading. The
	// child records the included file for each; every worker includes it once.
	child.autoloaders = append(child.autoloaders, rt.autoloaders...)
	child.classSources = append(child.classSources, rt.classSources...)

	// The declarations the tree contributed, replayed and not copied; the
	// fork's tables record where each came from.
	for program, filename := range rt.hoisted {
		_ = child.hoistOnce(program, filename)
	}
	for _, name := range rt.included {
		child.markIncluded(name)
	}

	// A fork exposes a host function that captured the parent as wrong;
	// userFns is rebuilt by the hoist above and not copied.
	return child
}

// copyEntries copies a host symbol table, sharing the entries.
func copyEntries(dst, src map[string]*funcEntry) {
	for name, entry := range src {
		dst[name] = entry
	}
}

// InvokeNamed runs the PHP function name with args, on a clean stack. A
// closure is not callable this way: it holds its defining scope.
func (rt *Runtime) InvokeNamed(name string, args ...any) (any, error) {
	if err := rt.runPrelude(); err != nil {
		return nil, err
	}
	entry, ok := rt.lookupEntry(name)
	if !ok {
		return nil, &LookupError{Symbol: name, Reason: "no PHP function of that name is declared"}
	}
	return rt.invokeEntry(entry, args, nil)
}

// DeclaredPrograms answers programs this runtime declares, by hoisting filename.
func (rt *Runtime) DeclaredPrograms() map[*model.Program]string {
	out := make(map[*model.Program]string, len(rt.hoisted))
	for program, filename := range rt.hoisted {
		out[program] = filename
	}
	return out
}

// SetPreparer records the host's binding installer, for Fork to replay.
func (rt *Runtime) SetPreparer(prepare func(*Runtime)) { rt.prepare = prepare }

// InvokeClosure runs a closure declaration on this runtime, in a scope holding
// its arguments alone.
//
// It runs on the caller's runtime and does not get the closure's defining scope:
// Captures must be false for the result to mean anything. A
// fresh statics bag per call is the other half: two goroutines running the same
// declaration accumulate into nothing shared.
func (rt *Runtime) InvokeClosure(decl *model.Closure, args ...any) (any, error) {
	if decl == nil {
		return nil, &LookupError{Symbol: "closure", Reason: "no declaration"}
	}
	env := closureEnv{statics: map[*model.StaticVar]map[string]any{}}
	if rt.entrypoint != "" {
		env.filename = rt.entrypoint
		env.directory = rt.fileDir(rt.entrypoint)
	}
	return rt.invokeClosure(decl, args, env)
}
