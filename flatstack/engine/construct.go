package engine

import (
	"strconv"
	"strings"

	"github.com/titpetric/phpscript/internal/phpval"
	"github.com/titpetric/phpscript/model"
)

func (st *execState) construct(class string, arguments []any) (result any, entered, handled bool, err error) {
	class = strings.TrimPrefix(class, "\\")
	decl := programClass(st.program, class)
	if decl == nil {
		return nil, false, false, nil
	}
	allocator, ok := st.host.(objectHost)
	if !ok {
		return nil, false, false, nil
	}
	value, allocated, allocErr := allocator.InstantiatePHP(class)
	if allocErr != nil || !allocated {
		return nil, false, allocated, allocErr
	}
	def, hasCtor := programConstructor(decl, st.program)
	if !hasCtor {
		return value, false, true, nil
	}
	// The constructed object rides on the call frame until the constructor
	// returns. Pushing it onto the caller's stack here would overwrite the
	// arguments slice st.args just cut from that same backing array.
	st.enterUserFrame(def, value, true, arguments)
	last := &st.callFrames[len(st.callFrames)-1]
	last.discardReturn = true
	last.constructResult = value
	return nil, true, true, nil
}

func programClass(program *Program, name string) *model.Class {
	folded := strings.ToLower(name)
	for _, class := range program.classes {
		if strings.ToLower(class.Name) == folded {
			return class
		}
	}
	return nil
}

func programConstructor(class *model.Class, program *Program) (userFuncDef, bool) {
	names := []string{"__construct", class.Name}
	if i := strings.LastIndexByte(class.Name, '\\'); i >= 0 {
		names = append(names, class.Name[i+1:])
	}
	for _, name := range names {
		if def, ok := lookupUserFunc(program, class.Name+"::"+name); ok {
			return def, true
		}
	}
	return userFuncDef{}, false
}

func loadLocal(host Host, program *Program, locals []any, initialized []bool, extras map[string]any, slot int) any {
	if initialized[slot] {
		return locals[slot]
	}
	if extra, ok := extras[program.localNames[slot]]; ok {
		return extra
	}
	return host.Lookup(program.localNames[slot])
}

func closureValue(program *Program, host Host, def closureDef, captured []localSeed) func(...any) (any, error) {
	return func(args ...any) (any, error) {
		seeds := make([]localSeed, 0, len(captured)+len(def.paramSlots))
		seeds = append(seeds, captured...)
		// Parameters follow the captures; a parameter of the same
		// name wins. php rejects that overlap outright. An argument the
		// caller omitted binds null, matching the interpreter's bindParams.
		for i, slot := range def.paramSlots {
			var value any
			if i < len(args) {
				value = args[i]
			}
			seeds = append(seeds, localSeed{slot: slot, value: value})
		}
		// run binds a fresh frame handle and puts the caller's back on the
		// way out. The snapshot usort() took before invoking this
		// comparator stays visible to usort()'s write-back.
		var result any
		if err := run(program, host, def.entryPC, seeds, nil, &result); err != nil {
			return nil, err
		}
		return result, nil
	}
}

func fastBinary(class int, left, right any) (any, bool) {
	if class == binConcat {
		if l, ok := left.(string); ok {
			switch r := right.(type) {
			case string:
				return l + r, true
			case int64:
				// The mixed shape hot loops build ($tag . $i);
				// FormatInt is exactly phpString's int spelling.
				return l + strconv.FormatInt(r, 10), true
			}
		} else if l, ok := left.(int64); ok {
			if r, ok := right.(string); ok {
				return strconv.FormatInt(l, 10) + r, true
			}
		}
		return nil, false
	}
	x, ok := left.(int64)
	if !ok {
		return nil, false
	}
	y, ok := right.(int64)
	if !ok {
		return nil, false
	}
	switch class {
	case binAdd:
		return phpval.AddInt(x, y), true
	case binSub:
		return phpval.SubInt(x, y), true
	case binMul:
		return phpval.MulInt(x, y), true
	case binDiv:
		if y == 0 {
			// A zero divisor is the host's: php throws DivisionByZeroError
			// there. This path answers values alone.
			return nil, false
		}
		return phpval.DivInt(x, y), true
	case binMod:
		if y == 0 {
			return nil, false
		}
		return phpval.ModInt(x, y), true
	case binLt:
		return x < y, true
	case binLe:
		return x <= y, true
	case binGt:
		return x > y, true
	case binGe:
		return x >= y, true
	case binEq, binIdent:
		return x == y, true
	case binNe, binNotIdent:
		return x != y, true
	}
	return nil, false
}

func applyNamedValues(program *Program, locals []any, initialized []bool, extras map[string]any, names map[string]any, refWrites []bool) map[string]any {
	for name, value := range names {
		if len(name) == 0 || name[0] == 0 {
			continue
		}
		if i, ok := program.nameSlots[name]; ok {
			if i >= len(refWrites) || !refWrites[i] {
				locals[i], initialized[i] = value, true
			}
			continue
		}
		if extras == nil {
			extras = make(map[string]any)
		}
		extras[name] = value
	}
	return extras
}

func lookupUserFunc(program *Program, key string) (userFuncDef, bool) {
	if def, ok := program.userFuncs[key]; ok {
		return def, true
	}
	if def, ok := program.userFuncsFold[strings.ToLower(key)]; ok {
		return def, true
	}
	return userFuncDef{}, false
}

func phpEmptyContainer(value any) bool {
	return value == nil
}
