package phpval_test

import (
	"math"
	"testing"

	"github.com/titpetric/phpscript/internal/phpval"
	"github.com/titpetric/phpscript/model"
)

// scriptArray builds a list-mode *model.Array of the given values, for the
// cases that require a script array.
func scriptArray(values ...any) *model.Array {
	out := model.NewArraySize(len(values))
	for _, v := range values {
		out.Append(v)
	}
	return out
}

// TestString pins each value to php's output for `(string)$v`.
//
// A second Go implementation makes a poor oracle: rendering a float and an
// unknown type with fmt's %v turns the shortest round-tripping float form and
// Go's struct dump into the expected answers. A php name is a
// behaviour claim settled by php. The want column is php's output for the
// same list, pasted.
func TestString(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "nil", value: nil, want: ""},
		{name: "empty string", value: "", want: ""},
		{name: "text", value: "text", want: "text"},
		{name: "true", value: true, want: "1"},
		{name: "false", value: false, want: ""},
		{name: "int64 zero", value: int64(0), want: "0"},
		{name: "int64 negative", value: int64(-1), want: "-1"},
		{name: "int64 4096", value: int64(4096), want: "4096"},
		{name: "int64 max", value: int64(math.MaxInt64), want: "9223372036854775807"},
		{name: "int64 min", value: int64(math.MinInt64), want: "-9223372036854775808"},
		{name: "int zero", value: 0, want: "0"},
		{name: "int negative", value: -1, want: "-1"},
		{name: "int 4096", value: 4096, want: "4096"},
		{name: "float zero", value: 0.0, want: "0"},
		{name: "float 1.5", value: 1.5, want: "1.5"},
		{name: "float negative", value: -0.25, want: "-0.25"},
		{name: "float 1e21", value: 1e21, want: "1.0E+21"},
		{name: "float 1e-7", value: 1e-7, want: "1.0E-7"},
		{name: "infinity", value: math.Inf(1), want: "INF"},
		{name: "not a number", value: math.NaN(), want: "NAN"},
		{name: "list of one", value: []string{"a"}, want: "Array"},
		{name: "script array", value: scriptArray("a"), want: "Array"},
		{name: "nested script array", value: scriptArray(scriptArray("a")), want: "Array"},
		{name: "map", value: map[string]any{"k": 1}, want: "Array"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := phpval.String(tt.value); got != tt.want {
				t.Errorf("String(%#v) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

// TestStringPrecisionMatchesEcho pins the reason the renderer moved here: the
// runner rendered a float at php's precision of 14; this rendered the
// shortest form that round-trips. One value printed two ways depending on
// its route via echo or a binding.
func TestStringPrecisionMatchesEcho(t *testing.T) {
	t.Parallel()
	tests := map[float64]string{
		0.1 * 0.2:   "0.02",
		1.0 / 3.0:   "0.33333333333333",
		1e20:        "1.0E+20",
		1e-7:        "1.0E-7",
		2.0:         "2",
		1234.5:      "1234.5",
		0.000123456: "0.000123456",
	}
	for in, want := range tests {
		if got := phpval.String(in); got != want {
			t.Errorf("String(%v) = %q, want %q", in, got, want)
		}
		if got := phpval.FloatString(in); got != want {
			t.Errorf("FloatString(%v) = %q, want %q", in, got, want)
		}
	}
}

// TestStringContextRefusesAnObject pins the only case a string context refuses,
// where a key or a var_dump does not; no __toString exists here. An object
// has no string form at all, and php's Error covers the case.
func TestStringContextRefusesAnObject(t *testing.T) {
	t.Parallel()
	object := model.NewObject(&model.Class{Name: "Point"})
	_, err := phpval.StringContext(object)
	if err == nil {
		t.Fatal("StringContext(*model.Object) returned no error")
	}
	thrown, ok := err.(*phpval.ConversionError)
	if !ok {
		t.Fatalf("StringContext returned %T, want *ConversionError", err)
	}
	if got, want := thrown.Error(), "Object of class Point could not be converted to string"; got != want {
		t.Errorf("ConversionError.Error() = %q, want %q", got, want)
	}
	if class := thrown.ThrowableClass(); class != "Error" {
		t.Errorf("ThrowableClass() = %q, want %q", class, "Error")
	}
	// An object that declares no class still names one: stdClass.
	bare := &phpval.ConversionError{}
	if got, want := bare.Error(), "Object of class stdClass could not be converted to string"; got != want {
		t.Errorf("ConversionError.Error() = %q, want %q", got, want)
	}
	// Everything with a string form passes through unchanged.
	for _, v := range []any{nil, "text", int64(7), 1.5, true, []string{"a"}} {
		got, err := phpval.StringContext(v)
		if err != nil {
			t.Fatalf("StringContext(%#v) returned %v", v, err)
		}
		if want := phpval.String(v); got != want {
			t.Errorf("StringContext(%#v) = %q, want %q", v, got, want)
		}
	}
}

// TestBytes pins the rule the value helpers ask about a []byte: it reads as
// the string those bytes form. A binding returning one returns text.
func TestBytes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		value any
		want  string
		ok    bool
	}{
		{name: "text", value: []byte("alpha"), want: "alpha", ok: true},
		{name: "empty", value: []byte{}, want: "", ok: true},
		{name: "nil slice", value: []byte(nil), want: "", ok: true},
		{name: "a string is not one", value: "alpha", want: "", ok: false},
		{name: "another slice is not one", value: []string{"alpha"}, want: "", ok: false},
		{name: "nil", value: nil, want: "", ok: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := phpval.Bytes(test.value)
			if got != test.want || ok != test.ok {
				t.Errorf("Bytes(%#v) = %q, %v, want %q, %v", test.value, got, ok, test.want, test.ok)
			}
		})
	}

	// String and GoString agree with it, and echo and var_dump read those.
	if got := phpval.String([]byte("alpha")); got != "alpha" {
		t.Errorf("String([]byte) = %q, want %q", got, "alpha")
	}
	if got, ok := phpval.GoString([]byte("alpha")); got != "alpha" || !ok {
		t.Errorf("GoString([]byte) = %q, %v, want %q, true", got, ok, "alpha")
	}
}

// TestInt pins Int against PHP's integer cast. Every expectation here
// comes from `php -r 'var_dump((int)$s);'`; this package's answer plays no part.
func TestInt(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want int64
	}{
		{"", 0},
		{"0", 0},
		{"42", 42},
		{" 42", 42},
		{"\t42", 42},
		{"\n 42", 42},
		{"42abc", 42},
		{"abc", 0},
		{"-7", -7},
		{"+7", 7},
		{"0x1f", 0},
		{"3.9", 3},
		{"  -12  ", -12},
		{"007", 7},
		{"12 34", 12},
		{"- 5", 0},
		// An exponent is part of the numeric prefix here and in a PHP cast.
		{"1e3", 1000},
		{"1.5e2", 150},
		{"9223372036854775807", math.MaxInt64},
		{"-9223372036854775807", -math.MaxInt64},
		{"-9223372036854775808", math.MinInt64},
		// PHP saturates at the int64 bounds, and neither wraps nor zeroes.
		{"99999999999999999999", math.MaxInt64},
		{"-99999999999999999999", math.MinInt64},
	}
	for _, tt := range tests {
		if got := phpval.Int(tt.in); got != tt.want {
			t.Errorf("Int(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

// TestDigits covers the decimal %d prints. An unsigned width prints the value
// it holds, where php's int clips at PHP_INT_MAX.
func TestDigits(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		in       any
		want     string
		negative bool
	}{
		{in: int64(42), want: "42"},
		{in: int64(-42), want: "-42", negative: true},
		{in: "12abc", want: "12"},
		{in: int8(-5), want: "-5", negative: true},
		{in: uint8(255), want: "255"},
		{in: uint64(math.MaxUint64), want: "18446744073709551615"},
		{in: uint(math.MaxUint64), want: "18446744073709551615"},
		{in: float32(2.5), want: "2"},
	} {
		got, negative := phpval.Digits(test.in)
		if got != test.want || negative != test.negative {
			t.Errorf("Digits(%#v) = %q/%t, want %q/%t", test.in, got, negative, test.want, test.negative)
		}
	}
}

// TestUint covers the bits %u, %b, %o and %x print: a typed value answers the
// bits it holds, and php's int the unsigned reading of them.
func TestUint(t *testing.T) {
	t.Parallel()
	for in, want := range map[any]uint64{
		int64(255):             255,
		int64(-1):              math.MaxUint64,
		int8(-1):               math.MaxUint64,
		uint8(255):             255,
		uint64(math.MaxUint64): math.MaxUint64,
		"7":                    7,
	} {
		if got := phpval.Uint(in); got != want {
			t.Errorf("Uint(%#v) = %d, want %d", in, got, want)
		}
	}
}

func TestFloat(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   any
		want float64
	}{
		{"leading digits", "12abc", 12},
		{"an exponent is part of the prefix", "1e3", 1000},
		{"surrounding space", "  7 ", 7},
		{"true", true, 1},
		{"false", false, 0},
		{"nil", nil, 0},
		{"leading zeroes", "007", 7},
		{"zero", "0", 0},
		{"negative fraction", "-3.5", -3.5},
		{"int", 5, 5},
		{"int64", int64(5), 5},
		{"whole float", 2.0, 2},
		{"empty", "", 0},
		{"no prefix", "abc", 0},
		{"bare fraction", ".5", 0.5},
		{"signed bare fraction", "+.5", 0.5},
		{"trailing point", "5.", 5},
		{"lone point", ".", 0},
		{"hex is a prefix of one digit", "0x1f", 0},
		{"fraction then letters", "1.5x", 1.5},
		{"plus sign", "+7", 7},
		{"space inside", "12 34", 12},
		{"detached sign", "- 5", 0},
		{"array", []string{"a"}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := phpval.Float(test.in); got != test.want {
				t.Errorf("Float(%#v) = %v, want %v", test.in, got, test.want)
			}
		})
	}
}

// TestFloatAgreesWithInt pins the invariant the leadingFloat/leadingInt pair
// exists for: whatever prefix one of them reads, the other reads the same
// number and Int and Float can never disagree about a string.
func TestFloatAgreesWithInt(t *testing.T) {
	t.Parallel()
	inputs := []string{
		"", "0", "42", " 42", "\t42", "42abc", "abc", "-7", "+7",
		"0x1f", "3.9", "  -12  ", "007", "12 34", "- 5", "1e3",
		".5", "-.5", "5.", ".", "1.5x", "\n 42",
	}
	for _, in := range inputs {
		if got, want := int64(phpval.Float(in)), phpval.Int(in); got != want {
			t.Errorf("int64(Float(%q)) = %d, Int(%q) = %d", in, got, in, want)
		}
	}
}

func TestNumber(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   any
		want any
	}{
		{"leading digits", "12abc", int64(12)},
		{"an exponent is part of the prefix", "1e3", float64(1000)},
		{"surrounding space", "  7 ", int64(7)},
		{"true", true, int64(1)},
		{"false", false, int64(0)},
		{"nil", nil, int64(0)},
		{"leading zeroes", "007", int64(7)},
		{"zero", "0", int64(0)},
		{"negative fraction", "-3.5", -3.5},
		{"int", 5, int64(5)},
		{"int64", int64(5), int64(5)},
		{"whole float stays a float", 2.0, 2.0},
		{"empty", "", int64(0)},
		{"no prefix", "abc", int64(0)},
		{"bare fraction", ".5", 0.5},
		{"trailing point", "5.", 5.0},
		{"integer string", "42", int64(42)},
		{"array", []string{"a"}, int64(0)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := phpval.Number(test.in)
			if got != test.want {
				t.Errorf("Number(%#v) = %#v, want %#v", test.in, got, test.want)
			}
			// The type is what this pins: int64(1) and float64(1) are not
			// interchangeable to abs() or array_sum().
			if _, ok := got.(int64); !ok {
				if _, ok := got.(float64); !ok {
					t.Errorf("Number(%#v) = %T, want int64 or float64", test.in, got)
				}
			}
		})
	}
}

func TestNumberMatchesIntAndFloat(t *testing.T) {
	t.Parallel()
	inputs := []any{
		"12abc", "1e3", "  7 ", true, false, nil, "007", "0", "-3.5",
		5, int64(5), 2.0, "", "abc", ".5", "5.",
	}
	for _, in := range inputs {
		switch n := phpval.Number(in).(type) {
		case int64:
			if n != phpval.Int(in) {
				t.Errorf("Number(%#v) = int64(%d), Int = %d", in, n, phpval.Int(in))
			}
		case float64:
			if n != phpval.Float(in) && !(math.IsNaN(n) && math.IsNaN(phpval.Float(in))) {
				t.Errorf("Number(%#v) = float64(%v), Float = %v", in, n, phpval.Float(in))
			}
		}
	}
}

// TestKey pins PHP's array key rules, read off php 8's output for
// `$a[<in>] = 1; foreach ($a as $k => $v)`.
func TestKey(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   any
		want any
	}{
		{"decimal string", "1", int64(1)},
		{"zero", "0", int64(0)},
		{"negative", "-2", int64(-2)},
		{"int widens", 1, int64(1)},
		{"int64 unchanged", int64(1), int64(1)},
		{"word", "abc", "abc"},
		{"empty string", "", ""},

		// Not canonical spellings and not integer keys.
		{"leading zero", "01", "01"},
		{"leading zeros", "007", "007"},
		{"zero padded zero", "00", "00"},
		{"signed leading zero", "-01", "-01"},
		{"signed zero prints as 0", "-0", "-0"},
		{"explicit plus", "+1", "+1"},
		{"space is not a decimal", " 1", " 1"},
		{"fraction stays a string", "1.5", "1.5"},
		{"exponent is not a decimal", "1e3", "1e3"},
		{"past int64", "9223372036854775808", "9223372036854775808"},

		// The other three scalar types have integer or string keys too.
		{"true is 1", true, int64(1)},
		{"false is 0", false, int64(0)},
		{"nil is the empty string", nil, ""},
		{"float truncates toward zero", 1.5, int64(1)},
		{"negative float truncates toward zero", -1.7, int64(-1)},
		{"float below one is zero", 0.4, int64(0)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := phpval.Key(test.in); got != test.want {
				t.Errorf("Key(%#v) = %#v, want %#v", test.in, got, test.want)
			}
		})
	}
}

// TestNumericKey covers the round trip Key rests on: a string becomes an
// integer key only when the integer prints back to the same string. php 8.5
// treats the string "08" as a key distinct from the integer 8. It reads "-9223372036854775809"
// as a string because the number has no int form.
func TestNumericKey(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want int64
		ok   bool
	}{
		{in: "0", want: 0, ok: true},
		{in: "8", want: 8, ok: true},
		{in: "10", want: 10, ok: true},
		{in: "-1", want: -1, ok: true},
		{in: "9223372036854775807", want: math.MaxInt64, ok: true},
		{in: "-9223372036854775808", want: math.MinInt64, ok: true},
		{in: ""},
		{in: "-"},
		{in: "08"},
		{in: "00"},
		{in: "-0"},
		{in: "-01"},
		{in: "+1"},
		{in: "1.0"},
		{in: " 1"},
		{in: "1 "},
		{in: "1e2"},
		{in: "abc"},
		{in: "1a"},
		{in: "9223372036854775808"},
		{in: "-9223372036854775809"},
	}
	for _, test := range tests {
		t.Run(test.in, func(t *testing.T) {
			got, ok := phpval.NumericKey(test.in)
			if got != test.want || ok != test.ok {
				t.Errorf("NumericKey(%q) = %d, %t, want %d, %t", test.in, got, ok, test.want, test.ok)
			}
		})
	}
}

// TestTruthy covers `if ($v)`. The string rule surprises: php
// 8.5 reads "0" as false, while "0.0" and "00" are true. The test is on
// the two exact spellings, not on numeric conversion. An empty collection is
// false; anything else lacking a length is true.
func TestTruthy(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   any
		want bool
	}{
		{name: "nil", in: nil},
		{name: "false", in: false},
		{name: "true", in: true, want: true},
		{name: "empty string", in: ""},
		{name: "zero string", in: "0"},
		{name: "zero point zero string", in: "0.0", want: true},
		{name: "padded zero string", in: "00", want: true},
		{name: "space", in: " ", want: true},
		{name: "word", in: "a", want: true},
		{name: "int64 zero", in: int64(0)},
		{name: "int64 one", in: int64(1), want: true},
		{name: "int64 negative", in: int64(-1), want: true},
		{name: "int zero", in: 0},
		{name: "int one", in: 1, want: true},
		{name: "float zero", in: 0.0},
		{name: "float negative zero", in: math.Copysign(0, -1)},
		{name: "float fraction", in: 0.5, want: true},
		{name: "empty script array", in: scriptArray()},
		{name: "script array of one zero", in: scriptArray(int64(0)), want: true},
		{name: "empty slice", in: []any{}},
		{name: "slice of one", in: []any{nil}, want: true},
		{name: "empty map", in: map[string]any{}},
		{name: "map of one", in: map[string]any{"k": nil}, want: true},
		{name: "object", in: model.NewObject(&model.Class{Name: "C"}), want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := phpval.Truthy(test.in); got != test.want {
				t.Errorf("Truthy(%#v) = %t, want %t", test.in, got, test.want)
			}
		})
	}
}
