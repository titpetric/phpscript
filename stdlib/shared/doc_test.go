package shared_test

import (
	"testing"

	"github.com/titpetric/phpscript/stdlib/shared"
)

func TestPair(t *testing.T) {
	t.Parallel()
	pairs := []shared.Pair{
		{Name: "a[b]", Value: "1"},
		{Name: "plain", Value: "x y"},
		{Name: "c[]", Value: "first"},
		{Name: "c[]", Value: "second"},
	}

	got := flatten(shared.ParsePairs(shared.Limits{}, pairs))
	want := "a.b=1 c.0=first c.1=second plain=x y"
	if got != want {
		t.Errorf("ParsePairs()\n got %q\nwant %q", got, want)
	}
}

func TestParsePairs(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		pairs  []shared.Pair
		limits shared.Limits
		want   string
	}{
		{
			name:  "no pairs",
			pairs: nil,
		},
		{
			name:  "the last value of a repeated name",
			pairs: []shared.Pair{{Name: "a", Value: "1"}, {Name: "a", Value: "2"}},
			want:  "a=2",
		},
		{
			name:  "an array written over a scalar",
			pairs: []shared.Pair{{Name: "a", Value: "1"}, {Name: "a[b]", Value: "2"}},
			want:  "a.b=2",
		},
		{
			name:  "a scalar written over an array",
			pairs: []shared.Pair{{Name: "a[b]", Value: "1"}, {Name: "a", Value: "2"}},
			want:  "a=2",
		},
		{
			name:  "a name is mangled at the top level alone",
			pairs: []shared.Pair{{Name: "a.b", Value: "1"}, {Name: "e[f.g]", Value: "2"}},
			want:  "a_b=1 e.f.g=2",
		},
		{
			name:  "an empty name is dropped",
			pairs: []shared.Pair{{Name: "", Value: "1"}, {Name: "a", Value: "2"}},
			want:  "a=2",
		},
		{
			name:   "pairs past the variable limit are dropped",
			pairs:  []shared.Pair{{Name: "a", Value: "1"}, {Name: "b", Value: "2"}, {Name: "c", Value: "3"}},
			limits: shared.Limits{MaxVars: 2},
			want:   "a=1 b=2",
		},
		{
			name:   "a name past the nesting limit is dropped whole",
			pairs:  []shared.Pair{{Name: "a[b][c]", Value: "1"}, {Name: "d[e]", Value: "2"}},
			limits: shared.Limits{MaxNesting: 1},
			want:   "d.e=2",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := flatten(shared.ParsePairs(test.limits, test.pairs)); got != test.want {
				t.Errorf("ParsePairs()\n got %q\nwant %q", got, test.want)
			}
		})
	}
}

func TestFormDecodingIsOneImplementation(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		raw  string
		want string
	}{
		{raw: "k%5Ba%20b%5D=1", want: "k.a b=1"},
		{raw: "a+b=1", want: "a_b=1"},
		{raw: "a=%2B1", want: "a=+1"},
	} {
		t.Run(test.raw, func(t *testing.T) {
			if got := flatten(shared.ParseStr(test.raw, shared.Limits{})); got != test.want {
				t.Errorf("ParseStr(%q)\n got %q\nwant %q", test.raw, got, test.want)
			}
		})
	}

	raw := shared.ParseStr("a&b=1", shared.Limits{})
	pairs := shared.ParsePairs(shared.Limits{}, []shared.Pair{{Name: "a"}, {Name: "b", Value: "1"}})
	if flatten(raw) != flatten(pairs) {
		t.Errorf("ParseStr() = %q and ParsePairs() = %q, want the same array", flatten(raw), flatten(pairs))
	}
}
