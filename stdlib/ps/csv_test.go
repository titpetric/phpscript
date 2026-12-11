package ps_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFPutCSVOutputStream(t *testing.T) {
	t.Parallel()
	out := runFS(t, t.TempDir(), nil, `<?php
$h = fopen("php://output", "w");
ob_start();
fputcsv($h, array("a", "b,c"));
$captured = ob_get_clean();
echo "captured:" . $captured;
fputcsv($h, array("direct"));
fclose($h);
echo "after-close";`)

	want := "captured:a,\"b,c\"\ndirect\nafter-close"
	if out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestFGetCSVKeepsThePosition(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	content := "first,\"multi\nline\"\nsecond,row\ntail"
	if err := os.WriteFile(filepath.Join(root, "data.csv"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	out := runFS(t, root, nil, `<?php
$h = fopen("data.csv", "r");
$row = fgetcsv($h);
echo count($row) . ":" . implode("|", $row) . ";";
echo stream_get_contents($h);
fclose($h);`)

	want := "2:first|multi\nline;second,row\ntail"
	if out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestFGetCSVLoopEndsFalse(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "data.csv"), []byte("a;b\nc;d\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := runFS(t, root, nil, `<?php
$h = fopen("data.csv", "r");
while (($row = fgetcsv($h, 0, ";")) !== false) {
	echo implode("|", $row) . ";";
}
fclose($h);
echo "done";`)

	if want := "a|b;c|d;done"; out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestCSVRefusesAForeignEnclosure(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "data.csv"), []byte("a,b\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := runFS(t, root, nil, `<?php
$w = fopen("php://output", "w");
try {
	fputcsv($w, array("a"), ",", "'");
	echo "written";
} catch (Exception $e) {
	echo "refused";
}
$r = fopen("data.csv", "r");
try {
	fgetcsv($r, 0, ",", "'");
	echo "|read";
} catch (Exception $e) {
	echo "|refused";
}
fclose($r);`)

	if want := "refused|refused"; out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestFOpenUnimplementedWrapper(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	out := runFS(t, root, nil, `<?php
var_dump(fopen("php://nowrapper", "r"));
$h = fopen("php://input", "r");
var_dump(stream_get_contents($h));
fclose($h);`)
	if want := "bool(false)\nstring(0) \"\"\n"; out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("fopen created %v in the root", entries)
	}
}
