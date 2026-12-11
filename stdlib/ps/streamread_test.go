package ps_test

import (
	"os"
	"path/filepath"
	"testing"
)

func streamRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "log.txt"), []byte("line1\nline2\nend"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestFreadAdvancesTheHandle(t *testing.T) {
	t.Parallel()
	out := runFS(t, streamRoot(t), nil, `<?php
$f = fopen("log.txt", "r");
echo "[", fread($f, 5), "][", ftell($f), "]";
echo "[", fread($f, 100), "]";
echo "[", fread($f, 5), "][", feof($f) ? "eof" : "open", "]";
fclose($f);`)
	if want := "[line1][5][\nline2\nend][][eof]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestFgetsKeepsTheNewline(t *testing.T) {
	t.Parallel()
	out := runFS(t, streamRoot(t), nil, `<?php
$f = fopen("log.txt", "r");
while (($line = fgets($f)) !== false) {
	echo "[", $line, "]";
}
echo feof($f) ? "eof" : "open";
fclose($f);`)
	if want := "[line1\n][line2\n][end]eof"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestFseekMovesByWhence(t *testing.T) {
	t.Parallel()
	out := runFS(t, streamRoot(t), nil, `<?php
echo "[", SEEK_SET, ",", SEEK_CUR, ",", SEEK_END, "]";
$f = fopen("log.txt", "r");
echo "[", fseek($f, 6, SEEK_SET), ",", ftell($f), ",", fread($f, 5), "]";
echo "[", fseek($f, 1, SEEK_CUR), ",", ftell($f), "]";
echo "[", fseek($f, -3, SEEK_END), ",", fread($f, 10), "]";
fclose($f);`)
	if want := "[0,1,2][0,6,line2][0,12][0,end]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestRewindReturnsToTheStart(t *testing.T) {
	t.Parallel()
	out := runFS(t, streamRoot(t), nil, `<?php
$f = fopen("log.txt", "r");
fread($f, 11);
echo "[", ftell($f), "]";
echo "[", rewind($f) ? "y" : "n", ",", ftell($f), ",", fread($f, 3), "]";
fclose($f);`)
	if want := "[11][y,0,lin]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestFeofAnswersTheReadThatRanOut(t *testing.T) {
	t.Parallel()
	out := runFS(t, streamRoot(t), nil, `<?php
$f = fopen("log.txt", "r");
echo "[", feof($f) ? "eof" : "open", "]";
fseek($f, 0, SEEK_END);
echo "[", feof($f) ? "eof" : "open", "]";
fread($f, 5);
echo "[", feof($f) ? "eof" : "open", "]";
rewind($f);
echo "[", feof($f) ? "eof" : "open", "]";
fclose($f);`)
	if want := "[open][open][eof][open]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestFeofOnAnUnseekableHandle(t *testing.T) {
	t.Parallel()
	out := runFS(t, streamRoot(t), nil, `<?php
echo "[", feof(fopen("php://output", "w")) ? "eof" : "open", "]";`)
	if want := "[open]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}
