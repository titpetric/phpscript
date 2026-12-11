package ps_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

func workdirTree() fstest.MapFS {
	return fstest.MapFS{
		"note.txt":         {Data: []byte("root")},
		"app/note.txt":     {Data: []byte("app")},
		"app/lib/note.txt": {Data: []byte("lib")},
		"app/boot.php":     {Data: []byte(`<?php $loaded = "app/boot.php";`)},
		"boot.php":         {Data: []byte(`<?php $loaded = "boot.php";`)},
	}
}

func runWorkdir(t *testing.T, src string) string {
	t.Helper()
	prog, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{SAPI: "cli", RootFS: workdirTree()})
	stdlib.Register(rt)
	if err := rt.Run(prog); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String()
}

func TestGetcwdIsWrittenFromTheSourceRoot(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		src  string
		want string
	}{
		{name: "root", src: `<?php echo getcwd();`, want: "/"},
		{name: "one level", src: `<?php chdir("app"); echo getcwd();`, want: "/app"},
		{name: "two levels", src: `<?php chdir("app"); chdir("lib"); echo getcwd();`, want: "/app/lib"},
		{name: "written from the root", src: `<?php chdir("app"); chdir("/"); echo getcwd();`, want: "/"},
		{name: "absolute", src: `<?php chdir("/app/lib"); echo getcwd();`, want: "/app/lib"},
		{name: "back up", src: `<?php chdir("app/lib"); chdir(".."); echo getcwd();`, want: "/app"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := runWorkdir(t, test.src); got != test.want {
				t.Errorf("%s = %q, want %q", test.src, got, test.want)
			}
		})
	}
}

func TestChdirCannotLeaveTheRoot(t *testing.T) {
	t.Parallel()
	for _, src := range []string{
		`<?php chdir(".."); echo getcwd();`,
		`<?php chdir("../../.."); echo getcwd();`,
		`<?php chdir("app"); chdir("../../.."); echo getcwd();`,
		`<?php chdir("/../.."); echo getcwd();`,
	} {
		if got := runWorkdir(t, src); got != "/" {
			t.Errorf("%s = %q, want %q", src, got, "/")
		}
	}
}

func TestChdirRefusesWhatIsNotADirectory(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		src  string
	}{
		{name: "missing", src: `<?php chdir("app"); var_dump(chdir("nope")); echo getcwd();`},
		{name: "a file", src: `<?php chdir("app"); var_dump(chdir("note.txt")); echo getcwd();`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if want := "bool(false)\n/app"; runWorkdir(t, test.src) != want {
				t.Errorf("%s = %q, want %q", test.src, runWorkdir(t, test.src), want)
			}
		})
	}
}

func TestWorkDirMovesEveryRelativePath(t *testing.T) {
	t.Parallel()
	got := runWorkdir(t, `<?php
echo file_get_contents("note.txt"), "|";
chdir("app");
include "boot.php";
echo $loaded, "|", file_get_contents("note.txt"), "|", implode(",", glob("*.txt")), "|";
chdir("lib");
echo file_get_contents("note.txt"), "|";
// A path written from the root ignores the working directory, as
// makes __DIR__ . "/x" name one file wherever chdir has been.
echo file_get_contents("/note.txt");`)
	if want := "root|app/boot.php|app|note.txt|lib|root"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestIncludeCacheIsKeyedByTheResolvedFile(t *testing.T) {
	t.Parallel()
	got := runWorkdir(t, `<?php
chdir("app");
include "boot.php";
echo $loaded, "|";
chdir("/");
include "boot.php";
echo $loaded;`)
	if want := "app/boot.php|boot.php"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestIncludeOnceDedupesOnTheResolvedFile(t *testing.T) {
	t.Parallel()
	got := runWorkdir(t, `<?php
chdir("app");
include_once "boot.php";
echo $loaded, "|";
chdir("/");
include_once "boot.php";
echo $loaded, "|";
require_once "boot.php";
echo $loaded;`)
	if want := "app/boot.php|boot.php|boot.php"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestWorkDirDoesNotOutliveASession(t *testing.T) {
	t.Parallel()
	prog, err := parser.Parse(`<?php echo getcwd(), "|"; chdir("app"); echo getcwd();`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{SAPI: "cli", RootFS: workdirTree()})
	stdlib.Register(rt)
	if err := rt.Run(prog); err != nil {
		t.Fatalf("first run: %v", err)
	}
	if want := "/|/app"; out.String() != want {
		t.Fatalf("first run = %q, want %q", out.String(), want)
	}

	var second strings.Builder
	rt.ResetSession(&second, nil)
	if err := rt.Run(prog); err != nil {
		t.Fatalf("second run: %v", err)
	}
	if want := "/|/app"; second.String() != want {
		t.Errorf("second run = %q, want %q; the working directory outlived the session", second.String(), want)
	}
}
