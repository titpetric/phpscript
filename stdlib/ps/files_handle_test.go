package ps_test

import (
	"testing"
)

func TestFileStream(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		src  string
		want string
	}{
		{
			name: "a short read at the end sets the flag",
			src: `<?php
$f = fopen("data.txt", "w+");
echo fwrite($f, "abcdef");
fseek($f, 0);
echo "/";
echo fread($f, 3);
echo "/";
echo feof($f) ? "eof" : "open";
echo "/";
echo fread($f, 10);
echo "/";
echo feof($f) ? "eof" : "open";
fclose($f);`,
			want: "6/abc/open/def/eof",
		},
		{
			name: "a seek clears the flag",
			src: `<?php
$f = fopen("data.txt", "w+");
fwrite($f, "abcdef");
fseek($f, -2, SEEK_END);
echo fread($f, 2);
echo "/";
echo feof($f) ? "eof" : "open";
fseek($f, 1);
echo "/";
echo fread($f, 2);
fclose($f);`,
			want: "ef/open/bc",
		},
		{
			name: "a read handle refuses a write",
			src: `<?php
$w = fopen("data.txt", "w");
fwrite($w, "x");
fclose($w);
$r = fopen("data.txt", "r");
var_export(fwrite($r, "y"));
fclose($r);`,
			want: "false",
		},
		{
			name: "a missing file answers false",
			src:  `<?php var_export(fopen("missing.txt", "r"));`,
			want: "false",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := runFS(t, t.TempDir(), nil, test.src); got != test.want {
				t.Errorf("echoed %q, want %q", got, test.want)
			}
		})
	}
}
