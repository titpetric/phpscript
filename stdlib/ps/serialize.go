package ps

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/titpetric/phpscript/internal/phpval"
	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/modelutil"
)

type serializeError struct {
	message string
}

func (e *serializeError) Error() string { return e.message }

func (e *serializeError) ThrowableClass() string { return "Exception" }

func phpSerialize(value any) (string, error) {
	var b strings.Builder
	if err := appendSerializeValue(&b, value, map[uintptr]bool{}); err != nil {
		return "", err
	}
	return b.String(), nil
}

func appendSerializeValue(b *strings.Builder, value any, active map[uintptr]bool) error {
	switch x := value.(type) {
	case nil:
		b.WriteString("N;")
		return nil
	case bool:
		if x {
			b.WriteString("b:1;")
		} else {
			b.WriteString("b:0;")
		}
		return nil
	case string:
		appendSerializeString(b, x)
		return nil
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32:
		b.WriteString("i:")
		b.WriteString(strconv.FormatInt(phpval.Int(x), 10))
		b.WriteByte(';')
		return nil
	case float32, float64:
		b.WriteString("d:")
		b.WriteString(serializeFloat(phpval.Float(x)))
		b.WriteByte(';')
		return nil
	}
	if bytes, ok := phpval.Bytes(value); ok {
		appendSerializeString(b, bytes)
		return nil
	}
	if width, ok := model.GoWidthOf(value); ok {
		if width.Float {
			b.WriteString("d:")
			b.WriteString(serializeFloat(phpval.Float(value)))
			b.WriteByte(';')
			return nil
		}
		b.WriteString("i:")
		b.WriteString(strconv.FormatInt(phpval.Int(value), 10))
		b.WriteByte(';')
		return nil
	}
	if modelutil.IsCollection(value) {
		return appendSerializeArray(b, value, active)
	}
	if isObjectLike(value) {
		return appendSerializeObject(b, value, active)
	}
	if reflect.ValueOf(value).Kind() == reflect.Func {
		return &serializeError{message: "serialize(): Serialization of 'Closure' is not allowed"}
	}
	return &serializeError{message: fmt.Sprintf("serialize(): Unsupported value type %T", value)}
}

func appendSerializeString(b *strings.Builder, value string) {
	b.WriteString("s:")
	b.WriteString(strconv.Itoa(len(value)))
	b.WriteString(":\"")
	b.WriteString(value)
	b.WriteString("\";")
}

func appendSerializeArray(b *strings.Builder, value any, active map[uintptr]bool) error {
	count, _ := modelutil.LenValues(value)
	b.WriteString("a:")
	b.WriteString(strconv.Itoa(count))
	b.WriteString(":{")
	var failure error
	modelutil.RangeValues(value, func(key, val any) bool {
		appendSerializeKey(b, key)
		if failure = appendSerializeValue(b, val, active); failure != nil {
			return false
		}
		return true
	})
	if failure != nil {
		return failure
	}
	b.WriteByte('}')
	return nil
}

func appendSerializeKey(b *strings.Builder, key any) {
	if text, ok := key.(string); ok {
		appendSerializeString(b, text)
		return
	}
	switch key.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		b.WriteString("i:")
		b.WriteString(strconv.FormatInt(phpval.Int(key), 10))
		b.WriteByte(';')
		return
	}
	if width, ok := model.GoWidthOf(key); ok && !width.Float {
		b.WriteString("i:")
		b.WriteString(strconv.FormatInt(phpval.Int(key), 10))
		b.WriteByte(';')
		return
	}
	appendSerializeString(b, phpval.String(key))
}

func appendSerializeObject(b *strings.Builder, value any, active map[uintptr]bool) error {
	var address uintptr
	if rv := reflect.ValueOf(value); rv.Kind() == reflect.Pointer && !rv.IsNil() {
		address = rv.Pointer()
	}
	if address != 0 {
		if active[address] {
			return &serializeError{message: "serialize(): Recursive serialization is not supported"}
		}
		active[address] = true
		defer delete(active, address)
	}
	class := classOf(value)
	if class == "" {
		class = "stdClass"
	}
	fields := objectFields(value)
	if class == "__PHP_Incomplete_Class" {
		class = incompleteSerializeName(value)
		fields = incompleteSerializeFields(fields)
	}
	b.WriteString("O:")
	b.WriteString(strconv.Itoa(len(class)))
	b.WriteString(":\"")
	b.WriteString(class)
	b.WriteString("\":")
	b.WriteString(strconv.Itoa(len(fields)))
	b.WriteString(":{")
	for _, field := range fields {
		appendSerializeString(b, serializePropertyName(value, field.name))
		if err := appendSerializeValue(b, field.value, active); err != nil {
			return err
		}
	}
	b.WriteByte('}')
	return nil
}

func incompleteSerializeName(value any) string {
	if object, ok := value.(*model.Object); ok {
		if name, ok := object.Prop("__PHP_Incomplete_Class_Name"); ok {
			if text, ok := name.(string); ok {
				return text
			}
		}
	}
	return "__PHP_Incomplete_Class"
}

func incompleteSerializeFields(fields []objectField) []objectField {
	out := fields[:0]
	for _, field := range fields {
		if field.name == "__PHP_Incomplete_Class_Name" {
			continue
		}
		out = append(out, field)
	}
	return out
}

func serializePropertyName(value any, name string) string {
	object, ok := value.(*model.Object)
	if !ok || object.Class == nil {
		return name
	}
	field, ok := object.Class.Field(name)
	if !ok {
		return name
	}
	switch field.Visibility {
	case "private":
		return "\x00" + object.Class.Name + "\x00" + name
	case "protected":
		return "\x00*\x00" + name
	}
	return name
}

func serializeFloat(value float64) string {
	switch {
	case math.IsInf(value, 1):
		return "INF"
	case math.IsInf(value, -1):
		return "-INF"
	case math.IsNaN(value):
		return "NAN"
	}
	s := strconv.FormatFloat(value, 'G', -1, 64)
	if i := strings.IndexByte(s, 'E'); i >= 0 {
		mantissa, exponent := s[:i], s[i+1:]
		if !strings.Contains(mantissa, ".") {
			mantissa += ".0"
		}
		sign := ""
		if exponent != "" && (exponent[0] == '+' || exponent[0] == '-') {
			sign, exponent = exponent[:1], exponent[1:]
		}
		exponent = strings.TrimLeft(exponent, "0")
		if exponent == "" {
			exponent = "0"
		}
		return mantissa + "E" + sign + exponent
	}
	return s
}
