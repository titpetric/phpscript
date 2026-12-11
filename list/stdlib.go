package list

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

// Stdlib returns everything the runtime options register: the functions, the classes and their methods, and the constants.
func Stdlib(options runner.Options) []Symbol {
	rt := stdlibRuntime(options)
	funcs, classes := apidoc.Reflect(rt)
	owners := stdlib.Owners(stdlib.Areas(stdlib.All))

	symbols := make([]Symbol, 0, len(funcs)+len(classes)+len(rt.DefinedConstants()))
	for _, f := range funcs {
		symbols = append(symbols, Symbol{
			Kind:      "function",
			Name:      f.Name,
			Signature: f.Name + "(" + paramTypes(f.Params) + "): " + f.Returns,
			Area:      owners.Funcs[f.Name],
		})
	}
	// The class rows come from DeclaredClasses and not from the reflected
	// constructors, because the two do not answer the same question. A script
	// can write new stdClass(), which has no Go constructor to reflect, and a
	// name that shares its constructor with others is still a name a script
	// types. The listing then agrees with the count the `info` command
	// reports.
	byName := map[string]apidoc.Class{}
	for _, c := range classes {
		for _, name := range append([]string{c.Name}, c.Aliases...) {
			byName[name] = c
		}
		for _, m := range c.Methods {
			symbols = append(symbols, Symbol{
				Kind:      "method",
				Name:      c.Name + "::" + m.Name,
				Signature: c.Name + "::" + m.Name + "(" + paramTypes(m.Params) + "): " + m.Returns,
				Area:      owners.Classes[c.Name],
			})
		}
	}
	for _, name := range rt.DeclaredClasses() {
		c, ok := byName[name]
		if !ok {
			symbols = append(symbols, Symbol{Kind: "class", Name: name, Signature: "new " + name + "()", Area: owners.Classes[name]})
			continue
		}
		symbols = append(symbols, Symbol{
			Kind:      "class",
			Name:      name,
			Signature: "new " + name + "(" + paramTypes(c.Params) + ")",
			Area:      owners.Classes[name],
		})
	}
	for name, value := range rt.DefinedConstants() {
		symbols = append(symbols, Symbol{Kind: "constant", Name: name, Signature: constantValue(value), Area: owners.Constants[name]})
	}

	sort.Slice(symbols, func(i, j int) bool {
		if symbols[i].Kind != symbols[j].Kind {
			return symbols[i].Kind < symbols[j].Kind
		}
		return symbols[i].Name < symbols[j].Name
	})
	return symbols
}

// StdlibClasses answers the named registered classes, or all classes a script can construct when given no name, each entry keyed by the name asked about.
func StdlibClasses(options runner.Options, names ...string) ([]apidoc.Class, error) {
	rt := stdlibRuntime(options)
	_, classes := apidoc.Reflect(rt)
	apidoc.Embedded().Apply(classes)

	byName := map[string]apidoc.Class{}
	for _, c := range classes {
		for _, name := range append([]string{c.Name}, c.Aliases...) {
			byName[name] = c
		}
	}
	if len(names) == 0 {
		names = constructedClasses(rt, byName)
	}

	out := make([]apidoc.Class, 0, len(names))
	for _, name := range names {
		c, ok := byName[name]
		if !ok {
			// stdClass is the declared class with no Go constructor: a
			// script writes new stdClass() and there is no bound type to
			// report properties, methods or a citation for.
			return nil, fmt.Errorf("%s: not a class with a Go constructor to describe", name)
		}
		out = append(out, c.Rename(name))
	}
	return out, nil
}

// StdlibDefinitions renders the named registered classes as PHP class definitions, or all classes a script can construct when given no name.
func StdlibDefinitions(options runner.Options, names ...string) (string, error) {
	classes, err := StdlibClasses(options, names...)
	if err != nil {
		return "", err
	}

	defs := make([]string, 0, len(classes))
	for _, c := range classes {
		defs = append(defs, c.PHP())
	}
	return strings.Join(defs, "\n"), nil
}

func constructedClasses(rt *runner.Runtime, byName map[string]apidoc.Class) []string {
	names := make([]string, 0, len(byName))
	for _, name := range rt.DeclaredClasses() {
		if _, ok := byName[name]; ok {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// StdlibMarkdown renders the registered surface as a markdown table, the same shape Markdown uses for a source listing.
func StdlibMarkdown(symbols []Symbol) string {
	rows := make([][]string, 0, len(symbols))
	for _, s := range symbols {
		rows = append(rows, []string{s.Kind, s.Name, cell(s.Signature), s.Area})
	}
	return markdownTable([]string{"Kind", "Name", "Signature", "Area"}, rows)
}

func stdlibRuntime(options runner.Options) *runner.Runtime {
	options.SAPI = "cli"
	options.SkipClassMap = true
	if options.RootFS == nil {
		options.RootFS = os.DirFS(".")
	}
	rt, _ := runner.New(io.Discard, options)
	stdlib.Register(rt)
	stdlib.RegisterFS(rt, ".")
	runner.NewContext().Register(rt)
	// A go listing answers for the whole go surface: the builtins and every
	// package area an import can reach.
	if options.GoRuntime() {
		for _, area := range runner.Namespaces() {
			if runner.InNamespace(area, runner.NamespaceGo) {
				rt.UseNamespace(area)
			}
		}
	}
	return rt
}

func paramTypes(params []apidoc.Param) string {
	parts := make([]string, 0, len(params))
	for _, p := range params {
		switch {
		case p.ByRef:
			parts = append(parts, "&$"+p.Name)
		case p.Variadic:
			parts = append(parts, p.Type+" ...")
		default:
			parts = append(parts, p.Type)
		}
	}
	return strings.Join(parts, ", ")
}

func constantValue(value any) string {
	switch v := value.(type) {
	case string:
		// Quoted and never concatenated: PHP_EOL is a newline, and a raw one
		// would break the row holding it.
		return strconv.Quote(v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	case nil:
		return "null"
	case error:
		return fmt.Sprint(v)
	}
	if opaque(reflect.TypeOf(value)) {
		return reflect.TypeOf(value).String()
	}
	return fmt.Sprint(value)
}

func opaque(kind reflect.Type) bool {
	switch kind.Kind() {
	case reflect.Pointer, reflect.Struct, reflect.Map, reflect.Slice, reflect.Array,
		reflect.Func, reflect.Chan, reflect.UnsafePointer:
		return true
	}
	return false
}
