package ps_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/phpscript/runner"
)

const walkSrc = `<?php
function walk(string $dir): void {
    $handle = opendir($dir);
    if ($handle === false) { echo "!", $dir, ";"; return; }
    $names = [];
    while (($name = readdir($handle)) !== false) {
        if ($name === "." || $name === "..") { continue; }
        $names[] = $name;
    }
    closedir($handle);
    sort($names);
    foreach ($names as $name) {
        $path = $dir . "/" . $name;
        if (is_dir($path)) { echo $name, "/;"; walk($path); continue; }
        echo $name, ";";
    }
}
walk(".");`

func TestOpendirWalksTheSourceFilesystem(t *testing.T) {
	t.Parallel()
	opts := runner.Options{RootFS: sourceTree()}
	got := runFSOptions(t, t.TempDir(), nil, opts, walkSrc)
	if want := "drafts/;three.txt;notes.md;one.txt;two.txt;"; got != want {
		t.Errorf("walk = %q, want %q", got, want)
	}
}

func TestOpendirWalksTheHost(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "drafts"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one.txt", "two.txt", "notes.md", "drafts/three.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got := runFS(t, root, nil, walkSrc)
	if want := "drafts/;three.txt;notes.md;one.txt;two.txt;"; got != want {
		t.Errorf("walk = %q, want %q", got, want)
	}
}

func TestReaddirListsDotAndDotDot(t *testing.T) {
	t.Parallel()
	opts := runner.Options{RootFS: sourceTree()}
	got := runFSOptions(t, t.TempDir(), nil, opts, `<?php
$handle = opendir("/");
$names = [];
while (($name = readdir($handle)) !== false) { $names[] = $name; }
closedir($handle);
echo implode(",", $names);`)
	if want := ".,..,drafts,notes.md,one.txt,two.txt"; got != want {
		t.Errorf("readdir = %q, want %q", got, want)
	}
}

func TestOpendirRefusesWhatIsNotADirectory(t *testing.T) {
	t.Parallel()
	opts := runner.Options{RootFS: sourceTree()}
	got := runFSOptions(t, t.TempDir(), nil, opts, `<?php
var_dump(opendir("one.txt"));
var_dump(opendir("missing"));`)
	if want := "bool(false)\nbool(false)\n"; got != want {
		t.Errorf("opendir = %q, want %q", got, want)
	}
}

func TestClosedirExhaustsTheHandle(t *testing.T) {
	t.Parallel()
	opts := runner.Options{RootFS: sourceTree()}
	got := runFSOptions(t, t.TempDir(), nil, opts, `<?php
$handle = opendir("/");
closedir($handle);
var_dump(readdir($handle));
var_dump(readdir("not a handle"));`)
	if want := "bool(false)\nbool(false)\n"; got != want {
		t.Errorf("readdir after closedir = %q, want %q", got, want)
	}
}

func TestOpendirIsJailedToTheRoot(t *testing.T) {
	t.Parallel()
	opts := runner.Options{RootFS: sourceTree()}
	got := runFSOptions(t, t.TempDir(), nil, opts, `<?php
var_dump(opendir("/etc") === false);
$handle = opendir("drafts/../..");
$names = [];
while (($name = readdir($handle)) !== false) { $names[] = $name; }
closedir($handle);
echo implode(",", $names);`)
	if want := "bool(true)\n.,..,drafts,notes.md,one.txt,two.txt"; got != want {
		t.Errorf("jailed opendir = %q, want %q", got, want)
	}
}
