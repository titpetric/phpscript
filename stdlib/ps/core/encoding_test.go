package core_test

import (
	"testing"

	"github.com/titpetric/phpscript/model"
)

// TestEncoding covers the base64, hex, URL and query-string encoders.
func TestEncoding(t *testing.T) {
	t.Parallel()

	t.Run("base64 encode", func(t *testing.T) {
		for _, tc := range []struct{ in, want string }{
			{in: "", want: ""},
			{in: "Hello", want: "SGVsbG8="},
			{in: "ab", want: "YWI="},
			{in: "abc", want: "YWJj"},
		} {
			if got := callPHP(t, "base64_encode", tc.in); got != tc.want {
				t.Errorf("base64_encode(%q) = %q, want %q", tc.in, got, tc.want)
			}
		}
	})

	t.Run("base64 decode", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			in     string
			strict []any
			want   any
		}{
			{name: "padded", in: "SGVsbG8=", want: "Hello"},
			{name: "whitespace is skipped", in: "SGVs bG8=", want: "Hello"},
			{name: "whitespace is skipped in strict mode too", in: "SGVs\nbG8=", strict: []any{true}, want: "Hello"},
			{name: "lenient mode drops a stray character", in: "SGVsbG8*", want: "Hello"},
			{name: "strict mode refuses a stray character", in: "SGVsbG8*", strict: []any{true}, want: false},
			{name: "strict mode refuses data after the padding", in: "SGVs=bG8", strict: []any{true}, want: false},
			{name: "strict mode refuses a lone trailing character", in: "SGVsbG8=Q", strict: []any{true}, want: false},
			{name: "the empty string", in: "", want: ""},
		} {
			t.Run(tc.name, func(t *testing.T) {
				args := append([]any{tc.in}, tc.strict...)
				if got := callPHP(t, "base64_decode", args...); got != tc.want {
					t.Errorf("base64_decode(%q, %v) = %#v, want %#v", tc.in, tc.strict, got, tc.want)
				}
			})
		}
	})

	t.Run("hex", func(t *testing.T) {
		if got, want := callPHP(t, "bin2hex", "AB"), "4142"; got != want {
			t.Errorf("bin2hex(%q) = %q, want %q", "AB", got, want)
		}
		if got, want := callPHP(t, "bin2hex", "\xff\x00"), "ff00"; got != want {
			t.Errorf("bin2hex of two bytes = %q, want %q", got, want)
		}
		if got := callPHP(t, "hex2bin", "4142"); got != "AB" {
			t.Errorf("hex2bin(%q) = %#v, want %q", "4142", got, "AB")
		}
		if got := callPHP(t, "hex2bin", "41a"); got != false {
			t.Errorf("hex2bin of an odd-length string = %#v, want false", got)
		}
		if got := callPHP(t, "hex2bin", "41zz"); got != false {
			t.Errorf("hex2bin of a non-hex character = %#v, want false", got)
		}
	})

	t.Run("url encode", func(t *testing.T) {
		for _, tc := range []struct {
			in   string
			form string
			raw  string
		}{
			{in: "a b~", form: "a+b%7E", raw: "a%20b~"},
			{in: "safe-_.", form: "safe-_.", raw: "safe-_."},
			{in: "k=v&x", form: "k%3Dv%26x", raw: "k%3Dv%26x"},
			{in: "", form: "", raw: ""},
		} {
			if got := callPHP(t, "urlencode", tc.in); got != tc.form {
				t.Errorf("urlencode(%q) = %q, want %q", tc.in, got, tc.form)
			}
			if got := callPHP(t, "rawurlencode", tc.in); got != tc.raw {
				t.Errorf("rawurlencode(%q) = %q, want %q", tc.in, got, tc.raw)
			}
		}
	})

	t.Run("url decode", func(t *testing.T) {
		if got, want := callPHP(t, "urldecode", "a+b%7E"), "a b~"; got != want {
			t.Errorf("urldecode(%q) = %q, want %q", "a+b%7E", got, want)
		}
		if got, want := callPHP(t, "rawurldecode", "a+b%20"), "a+b "; got != want {
			t.Errorf("rawurldecode(%q) = %q, want %q", "a+b%20", got, want)
		}
		if got, want := callPHP(t, "urldecode", "incomplete%"), "incomplete%"; got != want {
			t.Errorf("urldecode of an incomplete sequence = %q, want %q", got, want)
		}
	})

	t.Run("http_build_query", func(t *testing.T) {
		data := model.NewArray()
		data.Set("a", int64(1))
		nested := model.NewArray()
		nested.Set("c", int64(2))
		data.Set("b", nested)

		if got, want := callPHP(t, "http_build_query", data), "a=1&b%5Bc%5D=2"; got != want {
			t.Errorf("http_build_query() = %q, want %q", got, want)
		}

		flags := model.NewArray()
		flags.Set("on", true)
		flags.Set("off", false)
		flags.Set("gone", nil)
		if got, want := callPHP(t, "http_build_query", flags), "on=1&off=0"; got != want {
			t.Errorf("http_build_query() of booleans = %q, want %q", got, want)
		}
	})

	t.Run("parse_str", func(t *testing.T) {
		var got any
		callPHP(t, "parse_str", "a[b]=1&c=2", func(value any) { got = value })

		array, ok := got.(*model.Array)
		if !ok {
			t.Fatalf("parse_str wrote %T, want *model.Array", got)
		}
		if value, _ := array.Get("c"); value != "2" {
			t.Errorf("c decoded as %#v, want the string \"2\"", value)
		}

		nested, _ := array.Get("a")
		inner, ok := nested.(*model.Array)
		if !ok {
			t.Fatalf("a[b] decoded to %T, want *model.Array", nested)
		}
		if value, _ := inner.Get("b"); value != "1" {
			t.Errorf("a[b] decoded as %#v, want the string \"1\"", value)
		}
	})
}
