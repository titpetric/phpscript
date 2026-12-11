package ps_test

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/titpetric/phpscript/runner"
)

func sourceTree() fstest.MapFS {
	return fstest.MapFS{
		"one.txt":          {Data: []byte("one"), ModTime: sourceModTime},
		"two.txt":          {Data: []byte("two")},
		"notes.md":         {Data: []byte("notes")},
		"drafts/three.txt": {Data: []byte("three")},
	}
}

var sourceModTime = time.Unix(1756600000, 0)

func TestGlobListsTheSourceFilesystem(t *testing.T) {
	t.Parallel()
	opts := runner.Options{RootFS: sourceTree()}
	for _, test := range []struct {
		pattern string
		want    string
	}{
		{pattern: "*.txt", want: "one.txt,two.txt"},
		{pattern: "*", want: "drafts,notes.md,one.txt,two.txt"},
		{pattern: "*/*.txt", want: "drafts/three.txt"},
		{pattern: "o?e.txt", want: "one.txt"},
		{pattern: "*.json", want: ""},
	} {
		t.Run(test.pattern, func(t *testing.T) {
			got := runFSOptions(t, t.TempDir(), nil, opts, `<?php echo implode(",", glob("`+test.pattern+`"));`)
			if got != test.want {
				t.Errorf("glob(%q) = %q, want %q", test.pattern, got, test.want)
			}
		})
	}
}

func TestGlobIsJailedToTheSourceFilesystem(t *testing.T) {
	t.Parallel()
	opts := runner.Options{RootFS: sourceTree()}
	for _, test := range []struct {
		name    string
		pattern string
		want    string
	}{
		{name: "the host is not addressable", pattern: "/etc/host*", want: ""},
		{name: "slash is the source root", pattern: "/*", want: "/drafts,/notes.md,/one.txt,/two.txt"},
		{name: "climbing", pattern: "../*.txt", want: "one.txt,two.txt"},
		{name: "climbing twice", pattern: "drafts/../../*.txt", want: "one.txt,two.txt"},
		{name: "malformed", pattern: "[", want: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := runFSOptions(t, t.TempDir(), nil, opts, `<?php echo implode(",", glob("`+test.pattern+`"));`)
			if got != test.want {
				t.Errorf("glob(%q) = %q, want %q", test.pattern, got, test.want)
			}
		})
	}
}

func TestGlobOnTheHostAnswersRelativeToTheRoot(t *testing.T) {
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

	got := runFS(t, root, nil, `<?php echo implode(",", glob("*.txt")), "|", implode(",", glob("*/*.txt"));`)
	if want := "one.txt,two.txt|drafts/three.txt"; got != want {
		t.Errorf("glob = %q, want %q", got, want)
	}
}

func TestReadsUseTheSourceFilesystemUnderANamedRoot(t *testing.T) {
	t.Parallel()
	opts := runner.Options{RootFS: sourceTree()}
	got := runFSOptions(t, t.TempDir(), nil, opts, `<?php
echo file_get_contents("one.txt"), ";";
echo file_get_contents("drafts/three.txt"), ";";
echo file_exists("two.txt") ? "yes" : "no", ";";
echo file_exists("missing.txt") ? "yes" : "no", ";";
echo filemtime("one.txt"), ";";
echo filemtime("missing.txt");`)
	if want := "one;three;yes;no;1756600000;0"; got != want {
		t.Errorf("reads = %q, want %q", got, want)
	}
}
