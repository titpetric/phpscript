package ps_test

import (
	"testing"
)

func TestSerialize(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		expr string
		want string
	}{
		{expr: "null", want: "N;"},
		{expr: "true", want: "b:1;"},
		{expr: "false", want: "b:0;"},
		{expr: "42", want: "i:42;"},
		{expr: "-7", want: "i:-7;"},
		{expr: "1.5", want: "d:1.5;"},
		{expr: "1.0", want: "d:1;"},
		{expr: `"a\"b\\c"`, want: `s:5:"a"b\c";`},
		{expr: "[]", want: "a:0:{}"},
		{expr: "[1, 2]", want: "a:2:{i:0;i:1;i:1;i:2;}"},
		{expr: `["a" => 1, "b" => [true, null]]`, want: `a:2:{s:1:"a";i:1;s:1:"b";a:2:{i:0;b:1;i:1;N;}}`},
	} {
		got := runPHP(t, "<?php echo serialize("+tc.expr+");")
		if got != tc.want {
			t.Errorf("serialize(%s) = %q, want %q", tc.expr, got, tc.want)
		}
	}
}

func TestSerializeObject(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
class A { public $x = 1; private $y = "z"; protected $p = [1]; }
echo serialize(new A);`)
	want := "O:1:\"A\":3:{s:1:\"x\";i:1;s:4:\"\x00A\x00y\";s:1:\"z\";s:4:\"\x00*\x00p\";a:1:{i:0;i:1;}}"
	if got != want {
		t.Errorf("serialize(new A) = %q, want %q", got, want)
	}
}
