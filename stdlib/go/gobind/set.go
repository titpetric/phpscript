package gobind

import (
	"reflect"

	"github.com/titpetric/phpscript/runner"
)

// Set collects one go package's bindings.
type Set struct {
	path    string
	area    string
	entries []Entry
	seeds   []reflect.Type
}

// Bind files one name.
func (s *Set) Bind(name string, value any) *Set {
	s.entries = append(s.entries, Entry{Name: name, Value: value})
	return s
}

// Type files a type no bound signature reaches.
func (s *Set) Type(sample any) *Set {
	if kind := reflect.TypeOf(sample); kind != nil {
		s.seeds = append(s.seeds, kind)
	}
	return s
}

// Register installs the entries and the types they reach.
func (s *Set) Register(rt *runner.Runtime) {
	for _, entry := range s.entries {
		name := s.area + `\` + entry.Name
		if value := reflect.ValueOf(entry.Value); value.Kind() == reflect.Func {
			rt.RegisterFunc(name, entry.Value)
			continue
		}
		rt.SetConst(name, entry.Value)
	}
	for name, kind := range s.Types() {
		// A struct is what `new` makes sense of. An interface, a named map or
		// a func type the package declares reaches a script as the value a
		// binding answered with, and constructing one would answer a nil.
		if kind.Kind() != reflect.Struct {
			continue
		}
		// A host constructor wins: the walk fills only a name no host registered.
		if _, exists := rt.LookupConstructor(s.area + `\` + name); exists {
			continue
		}
		rt.RegisterConstructor(s.area+`\`+name, constructor(kind))
	}
}

func constructor(kind reflect.Type) any {
	return func() any { return reflect.New(kind).Interface() }
}
