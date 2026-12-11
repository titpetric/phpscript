package ps_test

import (
	"testing"
)

func TestMemoryStream(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		src  string
		want string
	}{
		{
			name: "write, rewind and read",
			src: `<?php
$m = fopen("php://memory", "w+");
echo fwrite($m, "hello");
echo "/";
rewind($m);
echo fread($m, 5);
echo "/";
echo feof($m) ? "eof" : "open";
fseek($m, 1);
echo "/";
echo fread($m, 1);
echo "/";
echo feof($m) ? "eof" : "open";
fclose($m);`,
			want: "5/hello/open/e/open",
		},
		{
			name: "append mode writes at the end",
			src: `<?php
$m = fopen("php://memory", "a+");
fwrite($m, "ab");
fwrite($m, "cd");
rewind($m);
echo stream_get_contents($m);
fclose($m);`,
			want: "abcd",
		},
		{
			name: "a closed stream cannot be read",
			src: `<?php
$m = fopen("php://memory", "w+");
fclose($m);
var_export(fread($m, 1));`,
			want: "false",
		},
		{
			name: "a read-only stream refuses a write",
			src: `<?php
$m = fopen("php://memory", "r");
var_export(fwrite($m, "x"));
fclose($m);`,
			want: "false",
		},
		{
			name: "temp with a memory bound opens",
			src: `<?php
$m = fopen("php://temp/maxmemory:1024", "w");
echo fwrite($m, "abc");
echo "/";
var_export(fclose($m));`,
			want: "3/true",
		},
		{
			name: "temp with an unknown argument refuses",
			src:  `<?php var_export(fopen("php://temp/nope", "w"));`,
			want: "false",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := runPHP(t, test.src); got != test.want {
				t.Errorf("echoed %q, want %q", got, test.want)
			}
		})
	}
}
