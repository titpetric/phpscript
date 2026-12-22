package ps_test

import (
	"os"
	"path/filepath"
	"testing"
)

func statRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "pages"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "pages", "index.php"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestStatAnswersForBothKinds(t *testing.T) {
	t.Parallel()
	out := runFS(t, statRoot(t), nil, `<?php
echo "[", is_file("pages/index.php") ? "y" : "n", is_file("pages") ? "y" : "n", "]";
echo "[", is_dir("pages") ? "y" : "n", is_dir("pages/index.php") ? "y" : "n", "]";
echo "[", filesize("pages/index.php"), "]";
echo "[", filetype("pages/index.php"), ",", filetype("pages"), "]";
echo "[", filesize("missing.php") === false ? "false" : "other", ",", filetype("missing.php") === false ? "false" : "other", "]";`)
	if want := "[yn][yn][5][file,dir][false,false]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestStatReturnsBothKeySets(t *testing.T) {
	t.Parallel()
	out := runFS(t, statRoot(t), nil, `<?php
$st = stat("pages/index.php");
echo "[", count($st), "][", implode(",", array_keys($st)), "]";
$names = ["dev", "ino", "mode", "nlink", "uid", "gid", "rdev", "size", "atime", "mtime", "ctime", "blksize", "blocks"];
$same = true;
$allInt = true;
foreach ($names as $i => $name) {
	$same = $same && $st[$i] === $st[$name];
	$allInt = $allInt && is_int($st[$i]);
}
echo "[", $same ? "same" : "diff", "][", $allInt ? "int" : "other", "]";
echo "[", $st["size"], "][", $st["size"] === filesize("pages/index.php") ? "size" : "nosize", "]";
echo "[", ($st["mode"] & 0170000) === 0100000 ? "reg" : "notreg", "]";
$dir = stat("pages");
echo "[", ($dir["mode"] & 0170000) === 0040000 ? "dir" : "notdir", "]";
echo "[", @stat("missing.php") === false ? "false" : "other", "]";`)
	want := "[26][0,1,2,3,4,5,6,7,8,9,10,11,12,dev,ino,mode,nlink,uid,gid,rdev,size,atime,mtime,ctime,blksize,blocks][same][int][5][size][reg][dir][false]"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestLstatDoesNotFollowSymlink(t *testing.T) {
	t.Parallel()
	root := statRoot(t)
	if err := os.Symlink("pages/index.php", filepath.Join(root, "link.php")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	out := runFS(t, root, nil, `<?php
$st = stat("link.php");
$lst = lstat("link.php");
echo "[", ($st["mode"] & 0170000) === 0100000 ? "file" : "other", "]";
echo "[", ($lst["mode"] & 0170000) === 0120000 ? "link" : "other", "]";
echo "[", $lst["size"], "][", @lstat("missing.php") === false ? "false" : "other", "]";`)
	if want := "[file][link][15][false]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestStatResolvesThroughTheBoundRoot(t *testing.T) {
	t.Parallel()
	out := runFS(t, statRoot(t), nil, `<?php
echo "[", is_file("/pages/index.php") ? "y" : "n", "]";
echo "[", is_dir("/") ? "y" : "n", "]";
chdir("pages");
echo "[", is_file("index.php") ? "y" : "n", "]";
echo "[", is_file("/etc/passwd") ? "y" : "n", "]";
echo "[", is_file("../../../../etc/passwd") ? "y" : "n", "]";`)
	if want := "[y][y][y][n][n]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestScandirListsTheDotEntries(t *testing.T) {
	t.Parallel()
	out := runFS(t, statRoot(t), nil, `<?php echo implode(",", scandir("pages"));`)
	if want := ".,..,index.php"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestPathinfoSplitsAPath(t *testing.T) {
	t.Parallel()
	out := runFS(t, statRoot(t), nil, `<?php
$info = pathinfo("a/b/c.txt");
echo "[", $info["dirname"], ",", $info["basename"], ",", $info["extension"], ",", $info["filename"], "]";
$bare = pathinfo("a/b/c");
echo "[", isset($bare["extension"]) ? "set" : "unset", ",", $bare["filename"], "]";`)
	if want := "[a/b,c.txt,txt,c][unset,c]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestRealpathAnswersInsideTheRoot(t *testing.T) {
	t.Parallel()
	out := runFS(t, statRoot(t), nil, `<?php
echo "[", realpath("pages/../pages/index.php"), "]";
echo "[", realpath("missing.php") === false ? "false" : "other", "]";`)
	if want := "[/pages/index.php][false]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}
