package ps

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/titpetric/phpscript/internal/phpval"
	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/modelutil"
	"github.com/titpetric/phpscript/runner"
)

type unserializeTypeError struct {
	message string
}

func (e *unserializeTypeError) Error() string { return e.message }

func (e *unserializeTypeError) ThrowableClass() string { return "TypeError" }

type unserializeValueError struct {
	message string
}

func (e *unserializeValueError) Error() string { return e.message }

func (e *unserializeValueError) ThrowableClass() string { return "ValueError" }

type unserializeClassPolicy int

const (
	allowAllClasses unserializeClassPolicy = iota
	denyAllClasses
	allowListedClasses
)

type unserializeOptions struct {
	policy   unserializeClassPolicy
	allowed  map[string]bool
	maxDepth int
}

func phpUnserialize(rt *runner.Runtime, data string, options ...any) (any, error) {
	opts, err := parseUnserializeOptions(options)
	if err != nil {
		return nil, err
	}
	parser := &unserializeParser{rt: rt, data: data, options: opts}
	value, ok := parser.parseValue(0)
	if parser.err != nil {
		return nil, parser.err
	}
	if !ok {
		return false, nil
	}
	return value, nil
}

func parseUnserializeOptions(options []any) (unserializeOptions, error) {
	opts := unserializeOptions{policy: allowAllClasses, maxDepth: 4096}
	if len(options) == 0 {
		return opts, nil
	}
	raw := options[0]
	if raw == nil || !modelutil.IsCollection(raw) {
		return opts, &unserializeTypeError{message: fmt.Sprintf("unserialize(): Argument #2 ($options) must be of type array, %s given", unserializeTypeName(raw))}
	}
	var failure error
	modelutil.RangeValues(raw, func(key, val any) bool {
		switch phpval.String(key) {
		case "allowed_classes":
			switch value := val.(type) {
			case bool:
				if value {
					opts.policy, opts.allowed = allowAllClasses, nil
				} else {
					opts.policy, opts.allowed = denyAllClasses, nil
				}
			default:
				if !modelutil.IsCollection(val) {
					failure = &unserializeTypeError{message: fmt.Sprintf("unserialize(): Option \"allowed_classes\" must be of type array|bool, %s given", unserializeTypeName(val))}
					return false
				}
				opts.policy = allowListedClasses
				opts.allowed = map[string]bool{}
				modelutil.RangeValues(val, func(_, name any) bool {
					opts.allowed[strings.ToLower(strings.TrimPrefix(phpval.String(name), "\\"))] = true
					return true
				})
			}
		case "max_depth":
			depth := phpval.Int(val)
			if depth < 0 {
				failure = &unserializeValueError{message: `unserialize(): Option "max_depth" must be greater than or equal to 0`}
				return false
			}
			opts.maxDepth = int(depth)
		}
		return true
	})
	return opts, failure
}

func unserializeTypeName(value any) string {
	switch value.(type) {
	case nil:
		return "null"
	case bool:
		return "bool"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return "int"
	case float32, float64:
		return "float"
	case string:
		return "string"
	}
	if _, ok := phpval.Bytes(value); ok {
		return "string"
	}
	if modelutil.IsCollection(value) {
		return "array"
	}
	return phpGetType(value)
}

type unserializeParser struct {
	rt      *runner.Runtime
	data    string
	pos     int
	refs    []any
	options unserializeOptions
	err     error
}

var incompleteClass = &model.Class{Name: "__PHP_Incomplete_Class"}

func (p *unserializeParser) parseValue(depth int) (any, bool) {
	if p.pos >= len(p.data) {
		return nil, false
	}
	switch p.data[p.pos] {
	case 'N':
		if !p.consumeString("N;") {
			return nil, false
		}
		p.pushRef(nil)
		return nil, true
	case 'b':
		value, ok := p.parseBool()
		if ok {
			p.pushRef(value)
		}
		return value, ok
	case 'i':
		value, ok := p.parseInt()
		if ok {
			p.pushRef(value)
		}
		return value, ok
	case 'd':
		value, ok := p.parseFloat()
		if ok {
			p.pushRef(value)
		}
		return value, ok
	case 's':
		value, ok := p.parseString()
		if ok {
			p.pushRef(value)
		}
		return value, ok
	case 'a':
		return p.parseArray(depth)
	case 'O':
		return p.parseObject(depth)
	case 'R', 'r':
		return p.parseReference()
	default:
		return nil, false
	}
}

func (p *unserializeParser) pushRef(value any) {
	p.refs = append(p.refs, value)
}

func (p *unserializeParser) enterContainer(depth int) bool {
	return p.options.maxDepth == 0 || depth+1 <= p.options.maxDepth
}

func (p *unserializeParser) parseArray(depth int) (any, bool) {
	if !p.enterContainer(depth) || !p.consumeString("a:") {
		return nil, false
	}
	text, ok := p.readUntil(':')
	if !ok {
		return nil, false
	}
	count, ok := parseUnserializeCount(text)
	if !ok || !p.consumeByte('{') {
		return nil, false
	}
	array := model.NewArray()
	p.pushRef(array)
	for i := 0; i < count; i++ {
		key, ok := p.parseKey()
		if !ok {
			return nil, false
		}
		value, ok := p.parseValue(depth + 1)
		if !ok {
			return nil, false
		}
		array.Set(key, value)
	}
	if !p.consumeByte('}') {
		return nil, false
	}
	return array, true
}

func (p *unserializeParser) parseObject(depth int) (any, bool) {
	if !p.enterContainer(depth) || !p.consumeString("O:") {
		return nil, false
	}
	className, ok := p.parseSizedString(`":`)
	if !ok {
		return nil, false
	}
	text, ok := p.readUntil(':')
	if !ok {
		return nil, false
	}
	count, ok := parseUnserializeCount(text)
	if !ok || !p.consumeByte('{') {
		return nil, false
	}
	object, ok := p.newObject(className)
	if !ok {
		return nil, false
	}
	p.pushRef(object)
	incomplete := object.Class == incompleteClass || (object.Class != nil && object.Class.Name == incompleteClass.Name)
	for i := 0; i < count; i++ {
		key, ok := p.parseKey()
		if !ok {
			return nil, false
		}
		value, ok := p.parseValue(depth + 1)
		if !ok {
			return nil, false
		}
		name := unserializePropertyName(key)
		if !incomplete {
			name = unmanglePropertyName(name)
		}
		object.SetProp(name, value)
	}
	if !p.consumeByte('}') {
		return nil, false
	}
	return object, true
}

func unserializePropertyName(key any) string {
	if name, ok := key.(string); ok {
		return name
	}
	if number, ok := key.(int64); ok {
		return strconv.FormatInt(number, 10)
	}
	return phpval.String(key)
}

func unmanglePropertyName(name string) string {
	if !strings.HasPrefix(name, "\x00") {
		return name
	}
	rest := name[1:]
	if index := strings.IndexByte(rest, 0); index >= 0 {
		return rest[index+1:]
	}
	return name
}

func (p *unserializeParser) newObject(className string) (*model.Object, bool) {
	if !p.classAllowed(className) {
		return p.incompleteObject(className), true
	}
	exists, err := p.rt.ClassExists(className, true)
	if err != nil {
		p.err = err
		return nil, false
	}
	if !exists {
		return p.incompleteObject(className), true
	}
	if _, ok := p.rt.LookupClass(className); !ok {
		return model.NewObject(&model.Class{Name: strings.TrimPrefix(className, "\\")}), true
	}
	object, err := p.rt.NewObject(className)
	if err != nil {
		p.err = err
		return nil, false
	}
	return object, true
}

func (p *unserializeParser) incompleteObject(className string) *model.Object {
	object := model.NewObject(incompleteClass)
	object.SetProp("__PHP_Incomplete_Class_Name", className)
	return object
}

func (p *unserializeParser) classAllowed(className string) bool {
	switch p.options.policy {
	case allowAllClasses:
		return true
	case denyAllClasses:
		return false
	default:
		return p.options.allowed[strings.ToLower(strings.TrimPrefix(className, "\\"))]
	}
}
