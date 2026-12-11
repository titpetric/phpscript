package shared_test

import (
	"testing"

	"github.com/titpetric/phpscript/stdlib/shared"
)

func TestURLDecode(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		in   string
		want string
	}{
		{in: "plain", want: "plain"},
		{in: "", want: ""},
		{in: "a+b", want: "a b"},
		{in: "a%20b", want: "a b"},
		{in: "a%2Bb", want: "a+b"},
		{in: "%41%42", want: "AB"},
		{in: "%7e", want: "~"},
		{in: "%7E", want: "~"},
		{in: "%zz", want: "%zz"},
		{in: "a%zzb", want: "a%zzb"},
		{in: "%4", want: "%4"},
		{in: "a%2", want: "a%2"},
		{in: "100%", want: "100%"},
		{in: "%%41", want: "%A"},
	} {
		t.Run(test.in, func(t *testing.T) {
			if got := shared.URLDecode(test.in); got != test.want {
				t.Errorf("URLDecode(%q) = %q, want %q", test.in, got, test.want)
			}
		})
	}
}

func TestRawURLDecode(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		in   string
		want string
	}{
		{in: "plain", want: "plain"},
		{in: "", want: ""},
		{in: "a+b", want: "a+b"},
		{in: "a%20b", want: "a b"},
		{in: "a%2Bb", want: "a+b"},
		{in: "%41%42", want: "AB"},
		{in: "%7e", want: "~"},
		{in: "%zz", want: "%zz"},
		{in: "%4", want: "%4"},
		{in: "%%41", want: "%A"},
	} {
		t.Run(test.in, func(t *testing.T) {
			if got := shared.RawURLDecode(test.in); got != test.want {
				t.Errorf("RawURLDecode(%q) = %q, want %q", test.in, got, test.want)
			}
		})
	}

	for _, in := range []string{"plain", "a%20b", "%41%42", "%zz", "100%"} {
		if shared.URLDecode(in) != shared.RawURLDecode(in) {
			t.Errorf("URLDecode(%q) = %q and RawURLDecode(%q) = %q differ on an input holding no plus",
				in, shared.URLDecode(in), in, shared.RawURLDecode(in))
		}
	}
}
