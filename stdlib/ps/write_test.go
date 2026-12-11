package ps_test

import (
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"testing"
)

func TestRenameAndCopy(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := runFS(t, root, nil, `<?php
if (rename("a.txt", "b.txt")) { echo "renamed"; } else { echo "rename-failed"; }
if (file_exists("a.txt")) { echo "|source-left"; } else { echo "|source-gone"; }
if (copy("b.txt", "sub/c.txt")) { echo "|copied"; } else { echo "|copy-failed"; }
if (rename("missing.txt", "d.txt")) { echo "|moved-nothing"; } else { echo "|no-source"; }`)

	want := "renamed|source-gone|copy-failed|no-source"
	if out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
	stored, err := os.ReadFile(filepath.Join(root, "b.txt"))
	if err != nil {
		t.Fatalf("read renamed file: %v", err)
	}
	if string(stored) != "content" {
		t.Fatalf("renamed file content = %q", stored)
	}
}

func TestCopyKeepsSource(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := runFS(t, root, nil, `<?php
if (copy("a.txt", "b.txt")) { echo "copied"; } else { echo "failed"; }
echo "|" . file_get_contents("a.txt") . "|" . file_get_contents("b.txt");`)

	if want := "copied|content|content"; out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestFilePutContents(t *testing.T) {
	t.Parallel()
	root := t.TempDir()

	out := runFS(t, root, nil, `<?php
var_dump(file_put_contents("a.txt", "one\n"));
var_dump(file_put_contents("a.txt", "two\n", FILE_APPEND));
var_dump(file_put_contents("a.txt", "three\n", FILE_APPEND | LOCK_EX));
var_dump(file_put_contents("a.txt", "over\n"));
var_dump(file_put_contents("missing-dir/a.txt", "x"));
echo file_get_contents("a.txt");`)

	want := "int(4)\nint(4)\nint(6)\nint(5)\nbool(false)\nover\n"
	if out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
	stored, err := os.ReadFile(filepath.Join(root, "a.txt"))
	if err != nil {
		t.Fatalf("read written file: %v", err)
	}
	if string(stored) != "over\n" {
		t.Fatalf("file content = %q, want %q", stored, "over\n")
	}
}

func TestChmod(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	name := filepath.Join(root, "a.txt")
	if err := os.WriteFile(name, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}

	out := runFS(t, root, nil, `<?php
if (chmod("a.txt", 0640)) { echo "ok"; } else { echo "failed"; }
if (chmod("missing.txt", 0640)) { echo "|missing-ok"; } else { echo "|missing-failed"; }`)
	if want := "ok|missing-failed"; out != want {
		t.Fatalf("got %q, want %q", out, want)
	}

	st, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	if got := st.Mode().Perm(); got != 0o640 {
		t.Fatalf("mode = %o, want %o", got, 0o640)
	}
}

func TestChownSelf(t *testing.T) {
	t.Parallel()
	me, err := user.Current()
	if err != nil {
		t.Skipf("current user: %v", err)
	}
	uid, err := strconv.Atoi(me.Uid)
	if err != nil {
		t.Skipf("non-numeric uid %q", me.Uid)
	}

	root := t.TempDir()
	name := filepath.Join(root, "a.txt")
	if err := os.WriteFile(name, []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := runFS(t, root, nil, `<?php
if (chown("a.txt", `+strconv.Itoa(uid)+`)) { echo "by-id"; } else { echo "by-id-failed"; }
if (chown("a.txt", "`+me.Username+`")) { echo "|by-name"; } else { echo "|by-name-failed"; }
if (chown("a.txt", "no-such-user-here")) { echo "|unknown-ok"; } else { echo "|unknown-failed"; }
if (chown("missing.txt", `+strconv.Itoa(uid)+`)) { echo "|missing-ok"; } else { echo "|missing-failed"; }`)

	want := "by-id|by-name|unknown-failed|missing-failed"
	if out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestChgrpSelf(t *testing.T) {
	t.Parallel()
	me, err := user.Current()
	if err != nil {
		t.Skipf("current user: %v", err)
	}
	gid, err := strconv.Atoi(me.Gid)
	if err != nil {
		t.Skipf("non-numeric gid %q", me.Gid)
	}

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := runFS(t, root, nil, `<?php
if (chgrp("a.txt", `+strconv.Itoa(gid)+`)) { echo "by-id"; } else { echo "by-id-failed"; }
if (chgrp("a.txt", "no-such-group-here")) { echo "|unknown-ok"; } else { echo "|unknown-failed"; }`)

	if want := "by-id|unknown-failed"; out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestWritesStayInRoot(t *testing.T) {
	t.Parallel()
	outside := t.TempDir()
	root := filepath.Join(outside, "root")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}

	out := runFS(t, root, nil, `<?php
if (touch("../escaped.txt")) { echo "touched"; } else { echo "failed"; }`)
	if out != "touched" {
		t.Fatalf("got %q", out)
	}
	if _, err := os.Stat(filepath.Join(outside, "escaped.txt")); !os.IsNotExist(err) {
		t.Fatalf("wrote outside the root: err = %v, want not-exist", err)
	}
	if _, err := os.Stat(filepath.Join(root, "escaped.txt")); err != nil {
		t.Fatalf("stat inside the root: %v", err)
	}
}
